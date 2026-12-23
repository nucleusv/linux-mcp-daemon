package compress

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func call(t *testing.T, args Args) (string, error) {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return Run(data)
}

func TestRoundTripAndRejectExistingFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	zipped := filepath.Join(dir, "source.gz")
	copied := filepath.Join(dir, "copy")
	payload := []byte("test\x00payload\n")
	if err := os.WriteFile(source, payload, 0600); err != nil {
		t.Fatal(err)
	}
	first := Args{Source: source, Destination: zipped, Operation: "gzip"}
	if _, err := call(t, first); err != nil {
		t.Fatal(err)
	}
	if _, err := call(t, first); err == nil {
		t.Fatal("overwrote existing destination")
	}
	if _, err := call(t, Args{Source: zipped, Destination: copied, Operation: "gunzip"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{source, copied} {
		got, err := os.ReadFile(name)
		if err != nil || string(got) != string(payload) {
			t.Fatalf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestInvalidGzipLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "invalid.gz")
	out := filepath.Join(dir, "result")
	if err := os.WriteFile(bad, []byte("not gzip"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := call(t, Args{Source: bad, Destination: out, Operation: "gunzip"}); err == nil {
		t.Fatal("accepted invalid gzip")
	}
	contents, err := os.ReadDir(dir)
	if err != nil || len(contents) != 1 {
		t.Fatalf("unexpected files after failure: %v, %v", contents, err)
	}
}
