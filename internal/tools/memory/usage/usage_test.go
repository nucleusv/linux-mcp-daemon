package usage

import (
	"encoding/json"
	"testing"
)

func TestHuman(t *testing.T) {
	for b, want := range map[uint64]string{0: "0B", 512: "512B", 2048: "2.0Ki", 1984507904: "1.8Gi", 560111616: "534Mi"} {
		if got := human(b); got != want {
			t.Errorf("human(%d) = %s, want %s", b, got, want)
		}
	}
}

func TestMemoryAccounting(t *testing.T) {
	const sample = "MemTotal: 1000 kB\nMemFree: 100 kB\nBuffers: 50 kB\nCached: 200 kB\nSReclaimable: 50 kB\n"
	for _, tc := range []struct {
		name, extra     string
		used, available uint64
	}{
		{"modern", "MemAvailable: 550 kB\n", 450, 550},
		{"explicit zero", "MemAvailable: 0 kB\n", 1000, 0},
		{"legacy", "", 600, 400},
		{"invalid", "MemAvailable: 1001 kB\n", 600, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := renderUsage(GetUsageArgs{OutputFormat: "json"}, []byte(sample+tc.extra))
			if err != nil {
				t.Fatal(err)
			}
			var got struct{ Total, Used, Free, BuffCache, Available uint64 }
			if err := json.Unmarshal([]byte(s), &got); err != nil {
				t.Fatal(err)
			}
			if got.Total != 1000*1024 || got.Used != tc.used*1024 || got.Free != 100*1024 || got.BuffCache != 300*1024 || got.Available != tc.available*1024 {
				t.Errorf("unexpected memory accounting: %s", s)
			}
		})
	}
}
