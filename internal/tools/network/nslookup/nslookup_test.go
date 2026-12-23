package nslookup

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestInvalidInput(t *testing.T) {
	if _, err := Nslookup([]byte(`{"host": "example.com", "record_type": "BOGUS"}`)); err == nil || !strings.Contains(err.Error(), "unsupported record type") {
		t.Errorf("bogus type: %v", err)
	}
	if _, err := Nslookup([]byte(`{"host": " "}`)); err == nil {
		t.Error("empty host accepted")
	}
	for _, input := range []string{`{"host":"example.test","timeout":0}`, `{"host":"example.test","timeout":21}`} {
		if _, err := Nslookup([]byte(input)); err == nil || !strings.Contains(err.Error(), "timeout must be from 1 to 20 seconds") {
			t.Errorf("accepted invalid timeout for %s: %v", input, err)
		}
	}
}

func TestDNSFixture(t *testing.T) {
	resolver, drops := localDNSFixture(t)
	t.Run("address", func(t *testing.T) {
		var result NslookupResponse
		got, err := lookup([]byte(`{"host":"answer.mcpd.test.","record_type":"A","timeout":3}`), resolver)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(got), &result); err != nil {
			t.Fatal(err)
		}
		if result.Host != "answer.mcpd.test." || len(result.Records) != 1 || result.Records[0] != (Record{Type: "A", Value: "192.0.2.23"}) {
			t.Fatalf("unexpected reply: %s", got)
		}
	})
	t.Run("nxdomain", func(t *testing.T) {
		got, err := lookup([]byte(`{"host":"missing.mcpd.test.","record_type":"A","timeout":3}`), resolver)
		if got != "" || err == nil || err.Error() != "missing.mcpd.test.: no such host" {
			t.Fatalf("NXDOMAIN returned %q, %v", got, err)
		}
	})
	t.Run("empty_answer", func(t *testing.T) {
		var result NslookupResponse
		got, err := lookup([]byte(`{"host":"answer.mcpd.test.","record_type":"TXT","timeout":3}`), resolver)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(got), &result); err != nil {
			t.Fatal(err)
		}
		if result.Records == nil || len(result.Records) != 0 {
			t.Fatalf("wanted an empty record array: %s", got)
		}
	})
	t.Run("whole_deadline", func(t *testing.T) {
		start := time.Now()
		got, err := lookup([]byte(`{"host":"drop.mcpd.test.","record_type":"ANY","timeout":1}`), resolver)
		elapsed := time.Since(start)
		if got != "" || err == nil || err.Error() != "DNS query timed out after 1s" {
			t.Fatalf("dropped query returned %q, %v", got, err)
		}
		if elapsed < time.Second || elapsed >= 3*time.Second {
			t.Fatalf("ANY deadline took %s, expected a single one-second budget", elapsed)
		}
		select {
		case <-drops:
		default:
			t.Fatal("the timeout test did not send a DNS packet to the fixture")
		}
	})
}

func localDNSFixture(t *testing.T) (*net.Resolver, <-chan struct{}) {
	t.Helper()
	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	drops := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, addr, err := server.ReadFromUDP(buf)
			if err != nil {
				return
			}
			reply, dropped := fixtureReply(buf[:n])
			if dropped {
				select {
				case drops <- struct{}{}:
				default:
				}
			} else if reply != nil {
				_, _ = server.WriteToUDP(reply, addr)
			}
		}
	}()
	t.Cleanup(func() {
		server.Close()
		<-done
	})
	dialer := &net.Dialer{}
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, server.LocalAddr().String())
		},
	}, drops
}

// fixtureReply accepts the uncompressed question sent by net.Resolver over UDP.
// It omits additional records and answers only the test names.
func fixtureReply(query []byte) ([]byte, bool) {
	if len(query) < 17 {
		return nil, false
	}
	labels := make([]string, 0, 3)
	offset := 12
	for offset < len(query) && query[offset] != 0 {
		length := int(query[offset])
		offset++
		if length > 63 || offset+length > len(query) {
			return nil, false
		}
		labels = append(labels, string(query[offset:offset+length]))
		offset += length
	}
	if offset+5 > len(query) {
		return nil, false
	}
	name := strings.Join(labels, ".")
	if name == "drop.mcpd.test" {
		return nil, true
	}
	qtype := binary.BigEndian.Uint16(query[offset+1 : offset+3])
	reply := append([]byte(nil), query[:offset+5]...)
	binary.BigEndian.PutUint16(reply[2:4], 0x8180) // Response with recursion available and NOERROR.
	clear(reply[6:12])                             // Reset answer, authority and additional counts.
	if name != "answer.mcpd.test" {
		reply[3] |= 3 // NXDOMAIN.
	} else if qtype == 1 {
		reply[7] = 1
		reply = append(reply, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 192, 0, 2, 23)
	}
	return reply, false
}
