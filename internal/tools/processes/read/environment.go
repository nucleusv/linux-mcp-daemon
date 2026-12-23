package read

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
)

func readEnvironmentView(args ProcessReadArgs) (string, error) {
	name := ""
	if raw, exact := strings.CutPrefix(args.Target, "env/"); exact {
		var err error
		name, err = url.PathUnescape(raw)
		if err != nil || raw == "" || strings.ContainsAny(raw, "/?#") || strings.ContainsAny(name, "=\x00") {
			return "", fmt.Errorf("invalid environment variable name")
		}
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", args.PID))
	if err != nil {
		return "", fmt.Errorf("read process environment: %w", err)
	}
	return selectEnvironment(data, name)
}

func selectEnvironment(data []byte, name string) (string, error) {
	if name != "" {
		result := struct {
			Name    string  `json:"name"`
			Present bool    `json:"present"`
			Value   *string `json:"value,omitempty"`
		}{Name: name}
		for entry := range bytes.SplitSeq(data, []byte{0}) {
			key, value, ok := bytes.Cut(entry, []byte{'='})
			if ok && string(key) == name {
				text := string(value)
				result.Present = true
				result.Value = &text
				break
			}
		}
		out, err := json.Marshal(result)
		return string(out), err
	}

	names := []string{}
	for entry := range bytes.SplitSeq(data, []byte{0}) {
		if key, _, ok := bytes.Cut(entry, []byte{'='}); ok && len(key) > 0 {
			names = append(names, string(key))
		}
	}
	slices.Sort(names)
	out, err := json.Marshal(slices.Compact(names))
	return string(out), err
}
