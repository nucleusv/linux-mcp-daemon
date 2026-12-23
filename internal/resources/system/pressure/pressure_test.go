package pressure

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPartialPressure(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cpu"), []byte("some avg10=1.25 avg60=0.50 avg300=0.10 total=1234\n"), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := readDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		CPU        map[string]map[string]float64
		Memory, IO struct{ Unavailable string }
	}
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		t.Fatal(err)
	}
	if result.CPU["some"]["avg10"] != 1.25 || result.CPU["some"]["total_us"] != 1234 || result.CPU["full"] != nil || result.Memory.Unavailable == "" || result.IO.Unavailable == "" {
		t.Fatalf("unexpected PSI result %s", data)
	}
}
