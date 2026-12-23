// Package archiveextract expands a tar archive into a new directory.
package archiveextract

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nucleusv/linux-mcp-daemon/internal/fsafe"
	"golang.org/x/sys/unix"
)

const maxBytes = 256 << 20
const maxEntries = 10000

type arguments struct {
	Path        string `json:"path"`
	Destination string `json:"destination"`
	Format      string `json:"format"`
	Compression string `json:"compression"`
	NoFollow    bool   `json:"_no_follow,omitempty"`
}

func Extract(data []byte) (string, error) {
	var args arguments
	if err := json.Unmarshal(data, &args); err != nil {
		return "", err
	}
	if !filepath.IsAbs(args.Path) || !filepath.IsAbs(args.Destination) {
		return "", fmt.Errorf("path and destination must be absolute")
	}
	if args.Format != "" && args.Format != "tar" {
		return "", fmt.Errorf("format must be tar when specified")
	}
	if args.Compression != "" && args.Compression != "gz" {
		return "", fmt.Errorf("compression must be gz when specified")
	}
	dest := filepath.Clean(args.Destination)
	if dest == "/" {
		return "", fmt.Errorf("destination must name a new directory")
	}
	source, err := openArchive(args)
	if err != nil {
		return "", err
	}
	defer source.Close()
	st, err := source.Stat()
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("archive path must name a regular file")
	}
	parent, err := openParent(filepath.Dir(dest), args.NoFollow)
	if err != nil {
		return "", err
	}
	defer parent.Close()
	if _, err := parent.Lstat(filepath.Base(dest)); err == nil {
		return "", fmt.Errorf("destination already exists: %s", dest)
	} else if !os.IsNotExist(err) {
		return "", err
	}

	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	tmpName := ".mcpd-extract-" + hex.EncodeToString(random[:])
	if err := parent.Mkdir(tmpName, 0700); err != nil {
		return "", err
	}
	published := false
	defer func() {
		if !published {
			_ = parent.RemoveAll(tmpName)
		}
	}()
	staging, err := parent.OpenRoot(tmpName)
	if err != nil {
		return "", err
	}
	defer staging.Close()
	entries, size, err := unpack(source, staging, args.Compression == "gz")
	if err != nil {
		return "", err
	}
	handle, err := parent.Open(".")
	if err != nil {
		return "", err
	}
	defer handle.Close()
	fd := int(handle.Fd())
	if err := unix.Renameat2(fd, tmpName, fd, filepath.Base(dest), unix.RENAME_NOREPLACE); err != nil {
		return "", fmt.Errorf("publish extracted directory %q: %w", dest, err)
	}
	published = true
	result, err := json.Marshal(map[string]any{"destination": dest, "entry_count": entries, "bytes_written": size})
	return string(result), err
}

func openArchive(args arguments) (*os.File, error) {
	if args.NoFollow {
		return fsafe.OpenFile(args.Path, os.O_RDONLY|unix.O_NONBLOCK)
	}
	return os.OpenFile(args.Path, os.O_RDONLY|unix.O_NONBLOCK, 0)
}

func openParent(path string, noFollow bool) (*os.Root, error) {
	if noFollow {
		node, err := fsafe.Open(path)
		if err != nil {
			return nil, err
		}
		defer node.Close()
		path = node.ProcPath()
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	f, err := root.Open(".")
	if err != nil {
		root.Close()
		return nil, err
	}
	defer f.Close()
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		root.Close()
		return nil, err
	}
	if (st.Uid != 0 && st.Uid != uint32(os.Geteuid())) || (st.Mode&0022 != 0 && st.Mode&unix.S_ISVTX == 0) {
		root.Close()
		return nil, fmt.Errorf("destination parent must be a trusted directory owned by root or the worker")
	}
	return root, nil
}

func unpack(source io.Reader, root *os.Root, requireGzip bool) (int, int64, error) {
	compressed := &io.LimitedReader{R: source, N: maxBytes + 1}
	peek := bufio.NewReader(compressed)
	var input io.Reader = peek
	if head, _ := peek.Peek(2); bytes.Equal(head, []byte{0x1f, 0x8b}) {
		zip, err := gzip.NewReader(peek)
		if err != nil {
			return 0, 0, err
		}
		defer zip.Close()
		input = zip
	} else if requireGzip {
		return 0, 0, fmt.Errorf("compression gz requires a gzip-compressed tar archive")
	}
	expanded := &io.LimitedReader{R: input, N: maxBytes + 1}
	archive := tar.NewReader(expanded)
	entries := map[string]bool{}
	count := 0
	var bytesWritten int64
	for {
		header, err := archive.Next()
		if expanded.N == 0 || compressed.N == 0 {
			return 0, 0, fmt.Errorf("archive exceeds the %d-byte scan limit", maxBytes)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, 0, err
		}
		count++
		if count > maxEntries {
			return 0, 0, fmt.Errorf("archive exceeds %d entries", maxEntries)
		}
		name, err := memberName(header.Name)
		if err != nil {
			return 0, 0, err
		}
		if name == "." && header.Typeflag == tar.TypeDir {
			continue
		}
		if entries[name] {
			return 0, 0, fmt.Errorf("duplicate archive member %q", name)
		}
		entries[name] = true
		switch header.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0700)
		case tar.TypeReg, tar.TypeRegA:
			if header.Size >= expanded.N {
				return 0, 0, fmt.Errorf("archive exceeds the %d-byte scan limit", maxBytes)
			}
			err = unpackFile(root, name, header.Size, archive)
			bytesWritten += header.Size
		default:
			return 0, 0, fmt.Errorf("archive member %q has unsupported type", name)
		}
		if err != nil {
			return 0, 0, err
		}
	}
	// Drain the compressed stream to check its checksum, still under the same limits.
	if _, err := io.Copy(io.Discard, expanded); err != nil {
		return 0, 0, err
	}
	if expanded.N == 0 || compressed.N == 0 {
		return 0, 0, fmt.Errorf("archive exceeds the %d-byte scan limit", maxBytes)
	}
	return len(entries), bytesWritten, nil
}

func memberName(raw string) (string, error) {
	if !filepath.IsLocal(raw) || strings.ContainsRune(raw, 0) {
		return "", fmt.Errorf("unsafe archive member path %q", raw)
	}
	for part := range strings.SplitSeq(raw, "/") {
		if part == ".." {
			return "", fmt.Errorf("unsafe archive member path %q", raw)
		}
	}
	return filepath.Clean(raw), nil
}

func unpackFile(root *os.Root, name string, size int64, input io.Reader) error {
	if err := root.MkdirAll(filepath.Dir(name), 0700); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.CopyN(file, input, size)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
