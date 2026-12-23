// Package lvm reads LVM2 metadata using its fixed reporting commands.
package lvm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type field struct{ source, name string }

var reports = map[string][]field{
	"pvs": {{"pv_name", "device"}, {"pv_uuid", "uuid"}, {"vg_name", "vg_name"}, {"pv_size", "size_bytes"}},
	"vgs": {{"vg_name", "name"}, {"vg_uuid", "uuid"}, {"vg_size", "size_bytes"}, {"vg_free", "free_bytes"}},
	"lvs": {{"lv_name", "name"}, {"lv_uuid", "uuid"}, {"vg_name", "vg_name"}, {"lv_size", "size_bytes"}, {"lv_attr", "attributes"}, {"devices", "devices"}},
}

// locate uses absolute paths so the worker never executes a utility from a user's PATH.
func locate(report string, stat func(string) (os.FileInfo, error)) (string, bool, error) {
	for _, name := range []string{report, "lvm"} {
		for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/bin", "/bin"} {
			path := filepath.Join(dir, name)
			st, err := stat(path)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return "", false, err
			}
			if st.Mode().IsRegular() && st.Mode().Perm()&0111 != 0 {
				return path, name == "lvm", nil
			}
		}
	}
	return "", false, os.ErrNotExist
}

func Availability(report string, stat func(string) (os.FileInfo, error)) string {
	_, _, err := locate(report, stat)
	if errors.Is(err, os.ErrNotExist) {
		return "Unavailable. Install the lvm2 package."
	}
	if err != nil {
		return "LVM2 availability is unknown."
	}
	return "LVM2 reporting command installed."
}

func Report(name string) (string, error) {
	fields, ok := reports[name]
	if !ok {
		return "", fmt.Errorf("unknown LVM report %q", name)
	}
	path, fallback, err := locate(name, os.Stat)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("cannot read LVM data: neither %s nor lvm was found in the worker environment. Install the lvm2 package in that environment", name)
		}
		return "", err
	}
	var columns []string
	for _, f := range fields {
		columns = append(columns, f.source)
	}
	args := []string{"--reportformat", "json", "--units", "b", "--nosuffix", "-o", strings.Join(columns, ",")}
	if fallback {
		args = append([]string{name}, args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"LC_ALL=C", "PATH=/usr/sbin:/usr/bin:/sbin:/bin"}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return decode(name, data, stderr.String())
}

func decode(name string, data []byte, warning string) (string, error) {
	var parsed struct {
		Report []map[string][]map[string]string `json:"report"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", err
	}
	records := make([]map[string]any, 0)
	found := false
	for _, section := range parsed.Report {
		rows, ok := section[strings.TrimSuffix(name, "s")]
		if !ok {
			continue
		}
		found = true
		for _, source := range rows {
			row := map[string]any{}
			for _, f := range reports[name] {
				v, ok := source[f.source]
				if !ok {
					return "", fmt.Errorf("%s report lacks %s", name, f.source)
				}
				v = strings.TrimSpace(v)
				switch {
				case v == "":
					row[f.name] = nil
				case strings.HasSuffix(f.name, "_bytes"):
					n, err := strconv.ParseUint(v, 10, 64)
					if err != nil {
						return "", fmt.Errorf("invalid %s: %w", f.source, err)
					}
					row[f.name] = n
				default:
					row[f.name] = v
				}
			}
			records = append(records, row)
		}
	}
	if !found {
		return "", fmt.Errorf("missing %s report", name)
	}
	result := map[string]any{name: records}
	if w := strings.TrimSpace(warning); w != "" {
		result["warning"] = w
	}
	encoded, err := json.Marshal(result)
	return string(encoded), err
}
