package activity

import (
	"reflect"
	"testing"
	"testing/fstest"
	"time"
)

func TestRequestBounds(t *testing.T) {
	params, count, delay, err := parseRequest(nil)
	if err != nil || params.View != "vmstat" || count != 1 || delay != 1 {
		t.Fatalf("unexpected defaults: %+v, %d, %d, %v", params, count, delay, err)
	}
	for _, raw := range []string{
		`{"view":"historical"}`,
		`{"count":0}`,
		`{"interval_seconds":0}`,
		`{"interval_seconds":1.5}`,
		`{"count":11}`,
		`{"count":3,"interval_seconds":7}`,
	} {
		if _, _, _, err := parseRequest([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestVMStatInterval(t *testing.T) {
	files := fstest.MapFS{
		"stat":    {Data: []byte("cpu 20 0 10 50 0 0 0 0 10 0\nintr 70\nctxt 100\nprocs_running 3\nprocs_blocked 1\n")},
		"meminfo": {Data: []byte("MemTotal: 1000 kB\nMemAvailable: 400 kB\nSwapTotal: 100 kB\nSwapFree: 90 kB\n")},
		"vmstat":  {Data: []byte("pgpgin 10\npgpgout 18\npswpin 2\npswpout 4\n")},
	}
	before := readSnapshot(files, "vmstat")
	files["stat"].Data = []byte("cpu 30 0 15 55 0 0 0 0 16 0\nintr 78\nctxt 108\nprocs_running 6\nprocs_blocked 0\n")
	files["vmstat"].Data = []byte("pgpgin 16\npgpgout 18\npswpin 2\npswpout 3\n")
	after := readSnapshot(files, "vmstat")
	got := interval("vmstat", before, after, 2)
	percent, ok := got["cpu_percent"].(map[string]float64)
	if !ok || percent["user"] != 20 || percent["guest"] != 30 || percent["system"] != 25 || percent["idle"] != 25 {
		t.Fatalf("unexpected CPU percentages (guest time must not be double counted): %v", got)
	}
	for key, want := range map[string]any{
		"block_read_bytes_per_second":  float64(3072),
		"block_write_bytes_per_second": float64(0),
		"swap_in_pages_per_second":     float64(0),
		"interrupts_per_second":        float64(4),
		"context_switches_per_second":  float64(4),
		"runnable_tasks":               uint64(6),
		"blocked_tasks":                uint64(0),
		"memory_used_bytes":            uint64(600 * 1024),
		"swap_used_bytes":              uint64(10 * 1024),
		"counter_resets":               []string{"swap_out_pages_per_second"},
	} {
		if !reflect.DeepEqual(got[key], want) {
			t.Errorf("%s = %v, want %v", key, got[key], want)
		}
	}
	for _, key := range []string{"swap_out_pages_per_second", "page_faults_per_second"} {
		if _, ok := got[key]; ok {
			t.Errorf("%s should be absent", key)
		}
	}
}

func TestNetworkInterval(t *testing.T) {
	const header = "Inter-|   Receive   | Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n"
	a, err := parseNetwork(header + "idle: 10 5 0 0 0 0 0 0 8 4 0 0 0 0 0 0\nremoved: 1 0 0 0 0 0 0 0 1 0 0 0 0 0 0 0\nreset: 10 5 0 0 0 0 0 0 9 5 0 0 0 0 0 0\n")
	if err != nil {
		t.Fatal(err)
	}
	b, err := parseNetwork(header + "idle: 10 5 0 0 0 0 0 0 8 4 0 0 0 0 0 0\nadded: 8 1 0 0 0 0 0 0 8 1 0 0 0 0 0 0\nreset: 4 5 0 0 0 0 0 0 13 5 0 0 0 0 0 0\n")
	if err != nil {
		t.Fatal(err)
	}
	rows := interfaceDiff(a, b, 2)
	if len(rows) != 4 {
		t.Fatalf("wrong interface count: %v", rows)
	}
	for i, state := range []string{"new", "available", "missing", "reset"} {
		if rows[i]["status"] != state {
			t.Errorf("unexpected interface row: %v", rows[i])
		}
	}
	if rows[1]["rx_bytes_per_second"] != float64(0) || rows[3]["tx_bytes_per_second"] != float64(2) {
		t.Errorf("unexpected interval rates: %v", rows)
	}
	if _, ok := rows[3]["rx_bytes_per_second"]; ok {
		t.Errorf("a reset produced an RX rate: %v", rows[3])
	}
}

func TestUnavailableSource(t *testing.T) {
	empty := fstest.MapFS{}
	before := readSnapshot(empty, "network")
	top := interval("network", before, readSnapshot(empty, "network"), 1)
	if _, ok := top["interfaces"]; ok {
		t.Fatalf("an unreadable table must not be reported as empty: %v", top)
	}
	if top["unavailable_sources"].(map[string]string)["/proc/net/dev"] == "" {
		t.Fatalf("missing error for unreadable table: %v", top)
	}
}

func TestCollectionOrder(t *testing.T) {
	files := fstest.MapFS{
		"stat":    {Data: []byte("procs_running 2\nprocs_blocked 0\n")},
		"loadavg": {Data: []byte("1.25 0.75 0.40 2/11 99\n")},
	}
	samples := collect("load", files, 3, 2*time.Millisecond)
	if len(samples) != 3 {
		t.Fatalf("unexpected sample count: %d", len(samples))
	}
	var prev time.Time
	for _, sample := range samples {
		end := sample["ended_at"].(time.Time)
		if !end.After(prev) || sample["elapsed_seconds"].(float64) < 0.002 {
			t.Errorf("unordered or short interval: %v", sample)
		}
		if sample["load_1m"] != 1.25 || sample["total_tasks"] != uint64(11) {
			t.Errorf("unexpected load data: %v", sample)
		}
		prev = end
	}
}
