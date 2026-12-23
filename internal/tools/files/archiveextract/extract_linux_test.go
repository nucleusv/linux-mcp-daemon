package archiveextract

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, headers ...tar.Header) []byte {
	t.Helper()
	var data bytes.Buffer
	zip := gzip.NewWriter(&data)
	writer := tar.NewWriter(zip)
	for _, entry := range headers {
		if err := writer.WriteHeader(&entry); err != nil {
			t.Fatal(err)
		}
		if entry.Typeflag == tar.TypeReg && entry.Size > 0 {
			if _, err := writer.Write(bytes.Repeat([]byte{'a'}, int(entry.Size))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zip.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func extractFixture(t *testing.T, base string, data []byte) (string, error) {
	t.Helper()
	if err := os.Chmod(base, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, "example.tar.gz")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(arguments{Path: path, Destination: filepath.Join(base, "unpacked")})
	if err != nil {
		t.Fatal(err)
	}
	return Extract(raw)
}

func TestExtractArchive(t *testing.T) {
	base := t.TempDir()
	data := fixture(t, tar.Header{Name: "./logs/", Typeflag: tar.TypeDir, Mode: 0755},
		tar.Header{Name: "./logs/one", Size: 3, Typeflag: tar.TypeReg, Mode: 0644})
	if _, err := extractFixture(t, base, data); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, "unpacked", "logs", "one")
	found, err := os.ReadFile(path)
	if err != nil || string(found) != "aaa" {
		t.Fatalf("read %q: %v", found, err)
	}
	if _, err := extractFixture(t, base, data); err == nil {
		t.Fatal("replaced an existing directory")
	}
}

func TestExtractExplicitCompression(t *testing.T) {
	base := t.TempDir()
	if err := os.Chmod(base, 0700); err != nil {
		t.Fatal(err)
	}
	gzipped := filepath.Join(base, "compressed")
	if err := os.WriteFile(gzipped, fixture(t, tar.Header{Name: "log", Typeflag: tar.TypeReg}), 0600); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(base, "plain")
	var tarBytes bytes.Buffer
	writer := tar.NewWriter(&tarBytes)
	if err := writer.WriteHeader(&tar.Header{Name: "log", Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plain, tarBytes.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, source, format, compression string
		ok                                bool
	}{
		{"gzip", gzipped, "tar", "gz", true},
		{"plain", plain, "tar", "", true},
		{"mismatch", plain, "tar", "gz", false},
		{"invalid-format", gzipped, "zip", "gz", false},
		{"invalid-compression", gzipped, "tar", "gunzip", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dest := filepath.Join(base, tc.name+"-out")
			raw, err := json.Marshal(arguments{Path: tc.source, Destination: dest, Format: tc.format, Compression: tc.compression})
			if err != nil {
				t.Fatal(err)
			}
			_, err = Extract(raw)
			if (err == nil) != tc.ok {
				t.Fatalf("Extract error = %v, want success %t", err, tc.ok)
			}
			if tc.ok {
				if _, err := os.Stat(filepath.Join(dest, "log")); err != nil {
					t.Fatal(err)
				}
			} else if _, err := os.Stat(dest); !os.IsNotExist(err) {
				t.Fatalf("destination exists or could not be checked: %v", err)
			}
		})
	}
}

func TestRejectUnsafeArchiveAndRemoveStaging(t *testing.T) {
	ordinary := tar.Header{Name: "good", Size: 2, Typeflag: tar.TypeReg}
	bad := map[string][]byte{
		"up":        fixture(t, ordinary, tar.Header{Name: "../escape", Typeflag: tar.TypeReg}),
		"absolute":  fixture(t, ordinary, tar.Header{Name: "/absolute", Typeflag: tar.TypeReg}),
		"duplicate": fixture(t, ordinary, tar.Header{Name: "./good", Typeflag: tar.TypeReg}),
		"symlink":   fixture(t, ordinary, tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "../escape"}),
		"hardlink":  fixture(t, ordinary, tar.Header{Name: "link", Typeflag: tar.TypeLink, Linkname: "good"}),
		"device":    fixture(t, ordinary, tar.Header{Name: "device", Typeflag: tar.TypeChar, Devmajor: 1, Devminor: 3}),
	}
	damaged := fixture(t, ordinary)
	damaged[len(damaged)-8] ^= 255
	bad["checksum"] = damaged
	for name, data := range bad {
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			if _, err := extractFixture(t, base, data); err == nil {
				t.Fatal("accepted unsafe archive")
			}
			after, err := os.ReadDir(base)
			if err != nil || len(after) != 1 || after[0].Name() != "example.tar.gz" {
				t.Fatalf("left staged files: %v, %v", after, err)
			}
		})
	}
}
