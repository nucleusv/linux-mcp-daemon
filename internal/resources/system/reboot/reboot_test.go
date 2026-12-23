package reboot

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestProbe(t *testing.T) {
	tests := []struct {
		name     string
		files    fstest.MapFS
		state    string
		packages []string
	}{
		{name: "no provider", state: "unknown"},
		{name: "provider without marker", files: fstest.MapFS{provider: &fstest.MapFile{}}, state: "clear"},
		{name: "marker without package list", files: fstest.MapFS{marker: &fstest.MapFile{}}, state: "required"},
		{name: "marker with packages", files: fstest.MapFS{
			marker:           &fstest.MapFile{},
			marker + ".pkgs": &fstest.MapFile{Data: []byte("linux-image\nlibc6\nlinux-image\n")},
		}, state: "required", packages: []string{"linux-image", "libc6"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := probe(tt.files)
			if got.State != tt.state || !slices.Equal(got.Packages, tt.packages) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
