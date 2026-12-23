package archiveread

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
)

func makeArchive(t *testing.T, compressed bool, names ...string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	var target io.Writer = &buffer
	if compressed {
		zip := gzip.NewWriter(&buffer)
		target = zip
	}
	archive := tar.NewWriter(target)
	for _, name := range names {
		body := "ok\nERROR probe\n"
		if strings.HasPrefix(name, "large") {
			body = strings.Repeat("abc\n", maxTextBytes/4+1)
		}
		if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(archive, body); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	// Flush gzip before taking a slice of the buffer.
	if z, ok := target.(*gzip.Writer); ok {
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buffer.Bytes()
}

func TestArchiveInspection(t *testing.T) {
	for _, compressed := range []bool{false, true} {
		data := makeArchive(t, compressed, "dir/log", "large.log")
		listing, err := inspect(bytes.NewReader(data), arguments{}, nil)
		if err != nil || !strings.Contains(listing, `"name":"dir/log"`) {
			t.Fatalf("listing=%s err=%v", listing, err)
		}
		needle := "ERROR"
		match, err := textmatch.Compile(&needle, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		text, err := inspect(bytes.NewReader(data), arguments{Member: "dir/log", Contains: &needle}, match)
		if err != nil {
			t.Fatal(err)
		}
		var result memberContent
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			t.Fatal(err)
		}
		if result.Text != "ERROR probe\n" || result.Truncated {
			t.Fatalf("member=%+v", result)
		}
		pattern := "(?i)^error probe$"
		match, err = textmatch.Compile(nil, &pattern, false)
		if err != nil {
			t.Fatal(err)
		}
		text, err = inspect(bytes.NewReader(data), arguments{Member: "dir/log", Regex: &pattern}, match)
		if err != nil || !strings.Contains(text, "ERROR probe") {
			t.Fatalf("regex match: %s, %v", text, err)
		}
		text, err = inspect(bytes.NewReader(data), arguments{Member: "large.log"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			t.Fatal(err)
		}
		if !result.Truncated || len(result.Text) > maxTextBytes {
			t.Fatalf("expected bounded large member, got %d bytes", len(result.Text))
		}
	}
}

func TestDuplicateName(t *testing.T) {
	data := makeArchive(t, false, "same", "same")
	if _, err := inspect(bytes.NewReader(data), arguments{Member: "same"}, nil); err == nil {
		t.Fatal("accepted ambiguous member")
	}
}
