package logs

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/docker"
)

const maxSearchLines = 10000
const maxSearchBytes = 8 << 20

type logMatch struct {
	Stream    string `json:"stream"`
	Timestamp string `json:"timestamp,omitempty"`
	Line      string `json:"line"`
}

func searchLogs(input io.Reader, args Args, container, id string, limit int, match func(string) bool) (string, error) {
	bounded := &io.LimitedReader{R: input, N: maxSearchBytes + 1}
	pending := [2]bytes.Buffer{}
	rows := make([]logMatch, 0, limit)
	scanned, matched, size := 0, 0, 0
	add := func(stream int, line string) {
		scanned++
		var stamp string
		if args.Timestamps {
			if candidate, text, ok := strings.Cut(line, " "); ok {
				if _, err := time.Parse(time.RFC3339Nano, candidate); err == nil {
					stamp, line = candidate, text
				}
			}
		}
		if !match(line) {
			return
		}
		matched++
		if len(line) > maxLogBytes {
			return
		}
		for len(rows) > 0 && (len(rows) >= limit || size+len(line) > maxLogBytes) {
			size -= len(rows[0].Line)
			rows = rows[1:]
		}
		rows = append(rows, logMatch{Stream: [2]string{"stdout", "stderr"}[stream], Timestamp: stamp, Line: line})
		size += len(line)
	}
	err := docker.WalkLogFrames(bounded, maxSearchBytes+1, func(stream byte, payload []byte) {
		index := 0
		if stream == 2 {
			index = 1
		}
		for {
			line, after, ok := bytes.Cut(payload, []byte{'\n'})
			if !ok {
				pending[index].Write(payload)
				return
			}
			if pending[index].Len() > 0 {
				pending[index].Write(line)
				add(index, pending[index].String())
				pending[index].Reset()
			} else {
				add(index, string(line))
			}
			payload = after
		}
	})
	if err != nil {
		return "", err
	}
	status := "complete"
	if bounded.N == 0 {
		status = "byte_limit"
	} else {
		for stream := range pending {
			if pending[stream].Len() > 0 {
				add(stream, pending[stream].String())
			}
		}
		if scanned >= maxSearchLines {
			status = "line_limit"
		}
	}
	b, err := json.Marshal(map[string]any{"container": container, "id": id, "matches": rows, "scanned_lines": scanned, "matched_lines": matched, "omitted_matches": matched - len(rows), "scan_status": status})
	return string(b), err
}
