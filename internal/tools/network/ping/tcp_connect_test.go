package ping

import (
	"encoding/json"
	"fmt"
	"net"
	"testing"
)

func TestTCPConnect(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	args := []byte(fmt.Sprintf(`{"host":"127.0.0.1","port":%d}`, listener.Addr().(*net.TCPAddr).Port))
	check := func(want string, success bool) {
		t.Helper()
		out, err := TCPConnect(args)
		if err != nil {
			t.Fatal(err)
		}
		var response PingResponse
		if err := json.Unmarshal([]byte(out), &response); err != nil {
			t.Fatal(err)
		}
		if response.Status != want || response.Success != success {
			t.Fatalf("got %s, want status %q and success %t", out, want, success)
		}
	}
	check("connected", true)
	listener.Close()
	check("refused", false)
	if _, err := TCPConnect([]byte(`{"host":"127.0.0.1"}`)); err == nil {
		t.Fatal("expected a missing port to fail")
	}
}

func TestICMPDeniedBeforeRunningPing(t *testing.T) {
	_, err := ICMPPing([]byte(`{"host":"127.0.0.1","_network_policy":{"deny_private":true}}`))
	if err == nil || err.Error() != "destination 127.0.0.1 (127.0.0.1) is a private/internal address, blocked by this user's network policy (deny_private)" {
		t.Fatalf("expected a policy denial, got %v", err)
	}
}
