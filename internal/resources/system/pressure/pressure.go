// Package pressure reads pressure stall information in the worker's procfs.
package pressure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func Read(_ []byte) (string, error) {
	return readDirectory("/proc/pressure")
}

func readDirectory(dir string) (string, error) {
	data := map[string]any{"scope": "worker /proc/pressure"}
	for _, resource := range []string{"cpu", "memory", "io"} {
		raw, err := os.ReadFile(filepath.Join(dir, resource))
		if err != nil {
			data[resource] = map[string]string{"unavailable": err.Error()}
			continue
		}
		parsed := map[string]map[string]any{}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				return "", fmt.Errorf("invalid pressure row for %s", resource)
			}
			metrics := map[string]any{}
			for _, field := range fields[1:] {
				key, val, ok := strings.Cut(field, "=")
				if !ok {
					return "", fmt.Errorf("invalid pressure field %q", field)
				}
				if key == "total" {
					n, err := strconv.ParseUint(val, 10, 64)
					if err != nil {
						return "", err
					}
					metrics["total_us"] = n
				} else {
					n, err := strconv.ParseFloat(val, 64)
					if err != nil {
						return "", err
					}
					metrics[key] = n
				}
			}
			parsed[fields[0]] = metrics
		}
		data[resource] = parsed
	}
	out, err := json.Marshal(data)
	return string(out), err
}
