// Package archivecreate creates tar archives from directory trees.
package archivecreate

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/nucleusv/linux-mcp-daemon/internal/fsafe"
	"github.com/nucleusv/linux-mcp-daemon/internal/tools/files/atomicfile"
	"golang.org/x/sys/unix"
)

const maxSourceBytes = 256 << 20
const maxEntries = 10000

type arguments struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Format      string `json:"format"`
	Compression string `json:"compression"`
	NoFollow    bool   `json:"_no_follow,omitempty"`
}

func Create(data []byte) (string, error) {
	var args arguments
	if err := json.Unmarshal(data, &args); err != nil {
		return "", err
	}
	if !filepath.IsAbs(args.Source) || !filepath.IsAbs(args.Destination) {
		return "", fmt.Errorf("source and destination must be absolute paths")
	}
	if args.Format != "tar" && args.Format != "tar.gz" {
		return "", fmt.Errorf("format must be tar or tar.gz")
	}
	if args.Compression != "" && args.Compression != "gz" {
		return "", fmt.Errorf("compression must be gz when specified")
	}
	compressed := args.Format == "tar.gz" || args.Compression == "gz"
	dest := filepath.Clean(args.Destination)
	if dest == "/" {
		return "", fmt.Errorf("destination must name a file")
	}
	root, err := openSource(args.Source, args.NoFollow)
	if err != nil {
		return "", err
	}
	defer root.Close()

	count := 0
	var size int64
	err = atomicfile.Create(dest, args.NoFollow, func(out *os.File) error {
		var target io.Writer = out
		if compressed {
			gzipWriter := gzip.NewWriter(out)
			target = gzipWriter
			n, err := writeArchive(root, target)
			closeErr := gzipWriter.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			count = n
		} else {
			n, err := writeArchive(root, target)
			if err != nil {
				return err
			}
			count = n
		}
		var err error
		size, err = out.Seek(0, io.SeekCurrent)
		return err
	})
	if err != nil {
		return "", err
	}
	result, err := json.Marshal(map[string]any{"destination": dest, "entry_count": count, "bytes_written": size})
	return string(result), err
}

func openSource(source string, noFollow bool) (*os.Root, error) {
	if !noFollow {
		return os.OpenRoot(source)
	}
	node, err := fsafe.Open(source)
	if err != nil {
		return nil, err
	}
	defer node.Close()
	return os.OpenRoot(node.ProcPath())
}

func writeArchive(root *os.Root, out io.Writer) (int, error) {
	archive := tar.NewWriter(out)
	count := 0
	remaining := int64(maxSourceBytes)
	err := fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if name == "." {
			return nil
		}
		if count >= maxEntries {
			return fmt.Errorf("archive exceeds %d entries", maxEntries)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		mode := info.Mode()
		link := ""
		if mode&os.ModeSymlink != 0 {
			link, err = root.Readlink(name)
			if err != nil {
				return err
			}
		} else if !mode.IsDir() && !mode.IsRegular() {
			return fmt.Errorf("unsupported file type for %q", name)
		}
		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		header.Name = name
		if mode.IsDir() {
			header.Name += "/"
		}
		if header.Size > remaining {
			return fmt.Errorf("archive input exceeds %d bytes", maxSourceBytes)
		}
		if err := archive.WriteHeader(header); err != nil {
			return err
		}
		if mode.IsRegular() {
			if err := copyFile(root, name, info, archive); err != nil {
				return err
			}
		}
		count++
		remaining -= header.Size
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, archive.Close()
}

func copyFile(root *os.Root, name string, walkInfo fs.FileInfo, archive io.Writer) error {
	file, err := root.OpenFile(name, os.O_RDONLY|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil {
		return err
	}
	if !current.Mode().IsRegular() || !os.SameFile(current, walkInfo) || current.Size() != walkInfo.Size() {
		return fmt.Errorf("archive input changed during read: %q", name)
	}
	_, err = io.CopyN(archive, file, walkInfo.Size())
	return err
}
