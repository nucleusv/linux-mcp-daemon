// Package compress writes new gzip files or expands them into a new file.
package compress

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/nucleusv/linux-mcp-daemon/internal/fsafe"
	"github.com/nucleusv/linux-mcp-daemon/internal/tools/files/atomicfile"
	"golang.org/x/sys/unix"
)

const maxBytes = 256 << 20

type Args struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Operation   string `json:"operation"`
	NoFollow    bool   `json:"_no_follow,omitempty"`
}

func Run(raw []byte) (string, error) {
	return run(raw, "")
}

func Decompress(raw []byte) (string, error) {
	return run(raw, "gunzip")
}

func run(raw []byte, fixedOperation string) (string, error) {
	var args Args
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if !filepath.IsAbs(args.Source) || !filepath.IsAbs(args.Destination) {
		return "", fmt.Errorf("source and destination must be absolute paths")
	}
	if fixedOperation != "" {
		if args.Operation != "" {
			return "", fmt.Errorf("decompress does not take an operation")
		}
		args.Operation = fixedOperation
	} else if args.Operation == "" {
		args.Operation = "gzip"
	}
	if args.Operation != "gzip" && args.Operation != "gunzip" {
		return "", fmt.Errorf("operation must be gzip or gunzip")
	}
	args.Source = filepath.Clean(args.Source)
	args.Destination = filepath.Clean(args.Destination)
	if args.Source == args.Destination || args.Destination == "/" {
		return "", fmt.Errorf("destination must name a different file")
	}
	source, err := openSource(args)
	if err != nil {
		return "", err
	}
	defer source.Close()
	st, err := source.Stat()
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("source must be a regular file")
	}
	var inBytes, outBytes int64
	err = atomicfile.Create(args.Destination, args.NoFollow, func(out *os.File) error {
		var err error
		inBytes, outBytes, err = transfer(source, out, args.Operation)
		return err
	})
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(map[string]any{"destination": args.Destination, "input_bytes": inBytes, "output_bytes": outBytes})
	return string(data), err
}

func openSource(args Args) (*os.File, error) {
	if args.NoFollow {
		return fsafe.OpenFile(args.Source, os.O_RDONLY|unix.O_NONBLOCK)
	}
	return os.OpenFile(args.Source, os.O_RDONLY|unix.O_NONBLOCK, 0)
}

func transfer(source io.Reader, out *os.File, operation string) (int64, int64, error) {
	counted := &io.LimitedReader{R: source, N: maxBytes + 1}
	var err error
	if operation == "gzip" {
		zip := gzip.NewWriter(out)
		_, err = io.Copy(zip, counted)
		closeErr := zip.Close()
		if err == nil {
			err = closeErr
		}
	} else {
		zip, openErr := gzip.NewReader(counted)
		if openErr != nil {
			return 0, 0, openErr
		}
		defer zip.Close()
		copied, copyErr := io.Copy(out, io.LimitReader(zip, maxBytes+1))
		err = copyErr
		if copied > maxBytes {
			return 0, 0, fmt.Errorf("expanded output exceeds %d bytes", maxBytes)
		}
	}
	if counted.N == 0 {
		return 0, 0, fmt.Errorf("input exceeds %d bytes", maxBytes)
	}
	if err != nil {
		return 0, 0, err
	}
	end, err := out.Seek(0, io.SeekCurrent)
	return maxBytes + 1 - counted.N, end, err
}
