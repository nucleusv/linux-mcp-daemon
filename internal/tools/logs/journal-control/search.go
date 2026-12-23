package journal_control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
)

// searchJournal reads newest first so an old entry cannot displace a recent match.
func searchJournal(selection []string, args JournalControlArgs) (string, error) {
	limit := 20
	if args.MaxMatches != nil {
		limit = *args.MaxMatches
	}
	if limit < 1 || limit > 100 {
		return "", fmt.Errorf("max_matches must be between 1 and 100")
	}
	if args.Lines != 0 {
		return "", fmt.Errorf("use max_matches with contains or regex instead of lines")
	}
	match, err := textmatch.Compile(args.Contains, args.Regex, args.IgnoreCase)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", append(selection, "--quiet", "--reverse", "-n", "10001", "-o", "json", "--output-fields=MESSAGE")...)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", err
	}
	result, partial, err := readMatches(pipe, match, args.Reverse, limit)
	if partial || err != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	if err != nil {
		return "", err
	}
	if waitErr != nil && !partial {
		return "", fmt.Errorf("journalctl: %w: %s", waitErr, stderr.String())
	}
	return result, nil
}

type journalEntry struct {
	Message   string `json:"MESSAGE"`
	Timestamp string `json:"__REALTIME_TIMESTAMP"`
	Cursor    string `json:"__CURSOR"`
}

func readMatches(input io.Reader, match func(string) bool, reverse bool, limit int) (string, bool, error) {
	source := &io.LimitedReader{R: input, N: 8 << 20}
	dec := json.NewDecoder(source)
	rows := make([]journalEntry, 0, limit)
	scanned := 0
	status := "complete"
	for {
		var record struct {
			Message   json.RawMessage `json:"MESSAGE"`
			Timestamp string          `json:"__REALTIME_TIMESTAMP"`
			Cursor    string          `json:"__CURSOR"`
		}
		err := dec.Decode(&record)
		if source.N == 0 && err != nil {
			status = "byte_limit"
			break
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", false, err
		}
		if scanned == 10000 {
			status = "entry_limit"
			break
		}
		scanned++
		var message string
		if len(record.Message) == 0 || record.Message[0] != '"' || json.Unmarshal(record.Message, &message) != nil {
			continue
		}
		if match(message) {
			rows = append(rows, journalEntry{message, record.Timestamp, record.Cursor})
			if len(rows) == limit {
				status = "match_limit"
				break
			}
		}
	}
	if !reverse {
		slices.Reverse(rows)
	}
	data, err := json.Marshal(map[string]any{"entries": rows, "scanned": scanned, "scan_status": status})
	return string(data), status != "complete", err
}
