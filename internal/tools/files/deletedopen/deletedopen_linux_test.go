package deletedopen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestUnlinkedDescriptor(t *testing.T) {
	dir := t.TempDir()
	file, err := os.Create(filepath.Join(dir, "removed"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := os.Remove(file.Name()); err != nil {
		t.Fatal(err)
	}
	fd := int(file.Fd())
	check := func(want bool) {
		args, _ := json.Marshal(map[string]any{"mount": dir, "limit": 1000})
		result, err := List(args)
		if err != nil {
			t.Fatal(err)
		}
		var r report
		if err = json.Unmarshal([]byte(result), &r); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range r.Files {
			if f.PID == os.Getpid() && f.FD == fd && f.Path == file.Name()+" (deleted)" {
				found = true
			}
		}
		if found != want {
			t.Fatalf("descriptor visible: %t, want %t", found, want)
		}
	}
	check(true)
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	check(false)
}
