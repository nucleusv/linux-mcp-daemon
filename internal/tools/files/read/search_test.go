package readfile

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"
)

func TestGzipLiteralSearch(t *testing.T) {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	_, _ = writer.Write([]byte("Time.Out\nother\ntime.out\n" + strings.Repeat("ordinary\n", 150)))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	zipped := compressed.Bytes()
	var args ReadFileArgs
	if err := json.Unmarshal([]byte(`{"compression":"gzip","contains":"time.out","ignore_case":true,"max_matches":1}`), &args); err != nil {
		t.Fatal(err)
	}
	got, err := searchText(&compressed, args)
	if err != nil || !strings.Contains(got, `"line":3`) || !strings.Contains(got, `"matched_lines":2`) {
		t.Fatalf("%s: %v", got, err)
	}
	pattern := `(?i)^time\.out$`
	args.Contains, args.Regex = nil, &pattern
	got, err = searchText(bytes.NewReader(zipped), args)
	if err != nil || !strings.Contains(got, `"line":3`) || !strings.Contains(got, `"matched_lines":2`) {
		t.Fatalf("regex search: %s, %v", got, err)
	}
}
