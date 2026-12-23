package textmatch

import (
	"strings"
	"testing"
)

func TestCompileRegex(t *testing.T) {
	pattern := "(?i)^warn|error$"
	match, err := Compile(nil, &pattern, false)
	if err != nil || !match("WARN ready") || !match("fatal error") || match("ready") {
		t.Fatalf("unexpected matching result: %v", err)
	}
	if _, err := Compile(&pattern, &pattern, false); err == nil {
		t.Fatal("accepted both literal and regex")
	}
	for _, invalid := range []string{"", "[", "(?<=x)y", strings.Repeat("x", 4097)} {
		if _, err := Compile(nil, &invalid, false); err == nil {
			t.Fatalf("accepted an invalid pattern of length %d", len(invalid))
		}
	}
}
