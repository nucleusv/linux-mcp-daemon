// Package raid reads the status of Linux MD software RAID arrays.
package raid

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type member struct {
	Device string `json:"device"`
	Slot   int    `json:"slot"`
	Flags  string `json:"flags,omitempty"`
}

type progress struct {
	Operation string   `json:"operation"`
	Percent   *float64 `json:"percent,omitempty"`
	State     string   `json:"state,omitempty"`
}

type array struct {
	Name     string    `json:"name"`
	Level    string    `json:"level,omitempty"`
	State    string    `json:"state"`
	Mode     string    `json:"mode,omitempty"`
	Members  []member  `json:"members"`
	Expected *int      `json:"expected_devices,omitempty"`
	Active   *int      `json:"active_devices,omitempty"`
	Degraded *int      `json:"degraded_devices,omitempty"`
	Progress *progress `json:"progress,omitempty"`
}

var (
	memberSpec   = regexp.MustCompile(`^([^\s\[]+)\[([0-9]+)\](.*)$`)
	deviceCounts = regexp.MustCompile(`\[([0-9]+)/([0-9]+)\]`)
	mdAction     = regexp.MustCompile(`\b(recovery|resync|reshape|check|repair)\s*=\s*([0-9]+(?:\.[0-9]+)?%|[A-Z]+)`)
)

func Read(_ []byte) (string, error) {
	data, err := os.ReadFile("/proc/mdstat")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	out, marshalErr := json.Marshal(map[string]any{
		"source":    "/proc/mdstat",
		"available": err == nil,
		"arrays":    parse(string(data)),
	})
	return string(out), marshalErr
}

func parse(raw string) []array {
	arrays := []array{}
	for row := range strings.SplitSeq(raw, "\n") {
		fields := strings.Fields(row)
		if len(fields) == 0 {
			continue
		}
		if len(fields) >= 3 && fields[1] == ":" && (fields[2] == "active" || fields[2] == "inactive") {
			current := array{Name: fields[0], State: fields[2], Members: []member{}}
			for _, field := range fields[3:] {
				if strings.HasPrefix(field, "(") && strings.HasSuffix(field, ")") {
					current.Mode = strings.Trim(field, "()")
				} else if parts := memberSpec.FindStringSubmatch(field); parts != nil {
					slot, err := strconv.Atoi(parts[2])
					if err == nil {
						current.Members = append(current.Members, member{Device: parts[1], Slot: slot, Flags: parts[3]})
					}
				} else if current.Level == "" {
					current.Level = field
				}
			}
			arrays = append(arrays, current)
			continue
		}
		if len(arrays) == 0 || row[0] != ' ' && row[0] != '\t' {
			continue
		}
		current := &arrays[len(arrays)-1]
		if parts := deviceCounts.FindStringSubmatch(row); parts != nil {
			expected, expectedErr := strconv.Atoi(parts[1])
			active, activeErr := strconv.Atoi(parts[2])
			if expectedErr == nil && activeErr == nil && expected >= active {
				degraded := expected - active
				current.Expected, current.Active, current.Degraded = &expected, &active, &degraded
			}
		}
		if parts := mdAction.FindStringSubmatch(row); parts != nil {
			current.Progress = &progress{Operation: parts[1]}
			if val, ok := strings.CutSuffix(parts[2], "%"); ok {
				if pct, err := strconv.ParseFloat(val, 64); err == nil {
					current.Progress.Percent = &pct
				}
			} else {
				current.Progress.State = strings.ToLower(parts[2])
			}
		}
	}
	return arrays
}
