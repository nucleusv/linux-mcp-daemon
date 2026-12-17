package free

import (
	"encoding/json"
	"syscall"
	"testing"
)

func TestSpaceAccounting(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		blocks, free, avail, used uint64
		percent                   float64
	}{
		{"ordinary", 100, 60, 60, 40, 40},
		{"reserved", 100, 60, 40, 40, 50},
		{"only reserved left", 100, 10, 0, 90, 100},
		{"empty", 0, 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stat := syscall.Statfs_t{Bsize: 4096, Blocks: tc.blocks, Bfree: tc.free, Bavail: tc.avail}
			s, err := renderFree(GetFreeArgs{Path: "/", OutputFormat: "json"}, stat)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Total     uint64  `json:"total_bytes"`
				Used      uint64  `json:"used_bytes"`
				Available uint64  `json:"free_bytes"`
				Percent   float64 `json:"use_percent"`
			}
			if err := json.Unmarshal([]byte(s), &got); err != nil {
				t.Fatal(err)
			}
			if got.Total != tc.blocks*4096 || got.Used != tc.used*4096 || got.Available != tc.avail*4096 || got.Percent != tc.percent {
				t.Errorf("unexpected space accounting: %s", s)
			}
		})
	}
}
