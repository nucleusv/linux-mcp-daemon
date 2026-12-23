package readfile

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"

	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
)

// Reading one extra byte distinguishes an exactly full file from a partial scan.
const maxScanBytes = 8 << 20
const maxResultBytes = 1 << 20

type searchArgs struct {
	Compression string  `json:"compression,omitempty"`
	Contains    *string `json:"contains,omitempty"`
	Regex       *string `json:"regex,omitempty"`
	IgnoreCase  bool    `json:"ignore_case,omitempty"`
	MaxMatches  *int    `json:"max_matches,omitempty"`
	TailLines   *int    `json:"tail_lines,omitempty"`
}

func searchText(src io.Reader, args ReadFileArgs) (string, error) {
	matchesLine, err := textmatch.Compile(args.Contains, args.Regex, args.IgnoreCase)
	if err != nil {
		return "", err
	}
	if args.Compression == "gzip" {
		r, err := gzip.NewReader(src)
		if err != nil {
			return "", err
		}
		defer r.Close()
		src = r
	} else if args.Compression != "" && args.Compression != "plain" {
		return "", fmt.Errorf("compression must be plain or gzip")
	}
	if args.Offset != nil || args.Limit != nil {
		return "", fmt.Errorf("byte ranges are unavailable in line search mode")
	}
	limit := 100
	if args.MaxMatches != nil {
		limit = *args.MaxMatches
	}
	if args.TailLines != nil {
		if args.MaxMatches != nil || args.Contains != nil || args.Regex != nil {
			return "", fmt.Errorf("tail_lines cannot be combined with contains, regex or max_matches")
		}
		limit = *args.TailLines
	}
	if limit < 1 || limit > 1000 {
		return "", fmt.Errorf("result count must be from 1 to 1000")
	}
	first := 1
	if args.StartLine != nil {
		first = *args.StartLine
	}
	if first <= 0 || args.EndLine != nil && *args.EndLine < first {
		return "", fmt.Errorf("invalid line range")
	}
	// Cap expanded bytes as well as returned lines. Retain only complete lines when capped.
	data, err := io.ReadAll(io.LimitReader(src, maxScanBytes+1))
	if err != nil {
		return "", err
	}
	truncated := ""
	if len(data) > maxScanBytes {
		truncated = "scan_bytes"
		last := bytes.LastIndexByte(data[:maxScanBytes], '\n')
		data = data[:last+1]
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", fmt.Errorf("cannot read binary file")
	}
	type match struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	}
	matches := make([]match, 0, limit)
	line, total, retained := 0, 0, 0
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4096), maxScanBytes+1)
	for scanner.Scan() {
		line++
		if args.EndLine != nil && line > *args.EndLine {
			line--
			truncated = ""
			break
		}
		if line < first {
			continue
		}
		text := scanner.Text()
		if !matchesLine(text) {
			continue
		}
		total++
		if len(text) > maxResultBytes {
			return "", fmt.Errorf("matching line %d exceeds maximum result size", line)
		}
		for len(matches) > 0 && (len(matches) >= limit || retained+len(text) > maxResultBytes) {
			retained -= len(matches[0].Text)
			matches = matches[1:]
		}
		matches = append(matches, match{line, text})
		retained += len(text)
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	out, err := json.Marshal(map[string]any{"matches": matches, "matched_lines": total, "scanned_through_line": line, "scan_limit": truncated, "omitted_matches": total - len(matches)})
	return string(out), err
}
