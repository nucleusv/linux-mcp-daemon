// Package archiveread inspects tar files without extracting their entries.
package archiveread

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/nucleusv/linux-mcp-daemon/internal/fsafe"
	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
)

const maxScanBytes = 128 << 20
const maxEntries = 1000
const maxTextBytes = 256 << 10

type arguments struct {
	Path     string  `json:"path"`
	Member   string  `json:"member,omitempty"`
	Contains *string `json:"contains,omitempty"`
	Regex    *string `json:"regex,omitempty"`
	NoFollow bool    `json:"_no_follow,omitempty"`
}

type entry struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
	Link string `json:"link,omitempty"`
}

type memberContent struct {
	entry
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

func Read(raw []byte) (string, error) {
	var args arguments
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if !filepath.IsAbs(args.Path) {
		return "", fmt.Errorf("path must be absolute")
	}
	if (args.Contains != nil || args.Regex != nil) && args.Member == "" {
		return "", fmt.Errorf("contains or regex requires a member")
	}
	match, err := textmatch.Compile(args.Contains, args.Regex, false)
	if err != nil {
		return "", err
	}
	var file *os.File
	if args.NoFollow {
		file, err = fsafe.OpenFile(args.Path, os.O_RDONLY|syscall.O_NONBLOCK)
	} else {
		file, err = os.OpenFile(args.Path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	}
	if err != nil {
		return "", err
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("archive path must be a regular file")
	}
	return inspect(file, args, match)
}

func inspect(file io.Reader, args arguments, match func(string) bool) (string, error) {
	compressed := &io.LimitedReader{R: file, N: maxScanBytes + 1}
	reader := bufio.NewReader(compressed)
	var input io.Reader = reader
	if head, _ := reader.Peek(2); bytes.Equal(head, []byte{0x1f, 0x8b}) {
		gzipReader, err := gzip.NewReader(reader)
		if err != nil {
			return "", err
		}
		defer gzipReader.Close()
		input = gzipReader
	}
	expanded := &io.LimitedReader{R: input, N: maxScanBytes + 1}
	records := tar.NewReader(expanded)
	entries := []entry{}
	var member *memberContent
	reason := ""
	metadataBytes := 0
	for count := 0; ; count++ {
		header, err := records.Next()
		if compressed.N == 0 || expanded.N == 0 {
			reason = "byte_limit"
			break
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if count == maxEntries {
			reason = "entry_limit"
			break
		}
		meta := describe(header)
		if args.Member == "" {
			metadataBytes += len(meta.Name) + len(meta.Link)
			if metadataBytes > maxTextBytes {
				reason = "metadata_limit"
				break
			}
			entries = append(entries, meta)
			continue
		}
		if meta.Name != args.Member {
			continue
		}
		if member != nil {
			return "", fmt.Errorf("archive contains more than one member named %q", args.Member)
		}
		if meta.Type != "file" {
			return "", fmt.Errorf("archive member %q is not a regular file", args.Member)
		}
		text, err := io.ReadAll(io.LimitReader(records, maxTextBytes))
		if err != nil {
			return "", err
		}
		if bytes.IndexByte(text, 0) >= 0 {
			return "", fmt.Errorf("archive member is not text")
		}
		shortened := int64(len(text)) < meta.Size
		if shortened {
			if last := bytes.LastIndexByte(text, '\n'); last >= 0 {
				text = text[:last+1]
			}
			// The byte cap can fall in the middle of a UTF-8 rune.
			for range utf8.UTFMax - 1 {
				runeValue, size := utf8.DecodeLastRune(text)
				if runeValue != utf8.RuneError || size != 1 {
					break
				}
				text = text[:len(text)-1]
			}
		}
		if !utf8.Valid(text) {
			return "", fmt.Errorf("archive member is not UTF-8 text")
		}
		body := string(text)
		if args.Contains != nil || args.Regex != nil {
			var matches strings.Builder
			for line := range strings.SplitAfterSeq(body, "\n") {
				value := line
				if args.Regex != nil {
					value = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
				}
				if match(value) {
					matches.WriteString(line)
				}
			}
			body = matches.String()
		}
		member = &memberContent{entry: meta, Text: body, Truncated: shortened}
	}
	if args.Member != "" {
		if reason != "" {
			return "", fmt.Errorf("could not check the full archive for member %q: %s", args.Member, reason)
		}
		if member == nil {
			return "", fmt.Errorf("archive does not contain member %q", args.Member)
		}
		data, err := json.Marshal(member)
		return string(data), err
	}
	data, err := json.Marshal(map[string]any{"entries": entries, "scan_limit": reason})
	return string(data), err
}

func describe(record *tar.Header) entry {
	kind := "other"
	switch record.Typeflag {
	case tar.TypeReg, tar.TypeRegA, tar.TypeGNUSparse:
		kind = "file"
	case tar.TypeDir:
		kind = "directory"
	case tar.TypeSymlink:
		kind = "symlink"
	case tar.TypeLink:
		kind = "hardlink"
	case tar.TypeChar, tar.TypeBlock:
		kind = "device"
	case tar.TypeFifo:
		kind = "fifo"
	}
	return entry{Name: record.Name, Type: kind, Size: record.Size, Link: record.Linkname}
}
