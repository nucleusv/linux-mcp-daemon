// Package timesync reports clock synchronization from chrony or systemd-timesyncd.
package timesync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type status struct {
	Scope             string     `json:"scope"`
	Provider          string     `json:"provider"`
	State             string     `json:"state"`
	Source            string     `json:"source,omitempty"`
	ReachOctal        string     `json:"source_reach_octal,omitempty"`
	OffsetSeconds     *float64   `json:"offset_seconds,omitempty"`
	OffsetDirection   string     `json:"offset_direction,omitempty"`
	LastOffsetSeconds *float64   `json:"last_offset_seconds,omitempty"`
	LastUpdate        *time.Time `json:"last_update,omitempty"`
	SampleAgeSeconds  *float64   `json:"sample_age_seconds,omitempty"`
	Note              string     `json:"note,omitempty"`
}

func Read(_ []byte) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	out, err := json.Marshal(collect(ctx, command, timeSyncMarker, time.Now))
	return string(out), err
}

func collect(ctx context.Context, run func(context.Context, string, ...string) ([]byte, error), readMarker func() (time.Time, error), now func() time.Time) status {
	result := status{Scope: "worker view", Provider: "unknown", State: "unknown"}
	trackingCtx, trackingDone := context.WithTimeout(ctx, 2*time.Second)
	tracking, trackingErr := run(trackingCtx, "chronyc", "-n", "tracking")
	trackingDone()
	if trackingErr == nil {
		sources, sourcesErr := run(ctx, "chronyc", "-n", "sources")
		if sourcesErr != nil {
			result.Note = "chronyc sources did not return reachability"
			if accessDenied(sources, sourcesErr) {
				result.Note = "Access denied reading chrony source reachability"
			}
			sources = nil
		}
		return parseChrony(string(tracking), string(sources), result, now())
	}
	service, serviceErr := run(ctx, "systemctl", "is-active", "--quiet", "systemd-timesyncd.service")
	if serviceErr != nil {
		result.Note = "No supported time provider responded in this worker"
		if accessDenied(tracking, trackingErr) || accessDenied(service, serviceErr) {
			result.Note = "Access denied reading time provider status in this worker"
		}
		return result
	}

	result.Provider = "systemd-timesyncd"
	var denied []string
	source, sourceErr := run(ctx, "timedatectl", "show-timesync", "--property=ServerName", "--value")
	if sourceErr == nil {
		result.Source = strings.TrimSpace(string(source))
	} else if accessDenied(source, sourceErr) {
		denied = append(denied, "the selected source")
	}
	sync, syncErr := run(ctx, "timedatectl", "show", "--property=NTPSynchronized", "--value")
	if syncErr == nil {
		switch strings.TrimSpace(string(sync)) {
		case "yes":
			result.State = "synchronized"
		case "no":
			result.State = "unsynchronized"
		}
	} else if accessDenied(sync, syncErr) {
		denied = append(denied, "synchronization status")
	}
	if stamp, err := readMarker(); err == nil {
		result.setUpdate(stamp, now())
	} else if accessDenied(nil, err) {
		denied = append(denied, "the last successful synchronization")
	}
	if len(denied) != 0 {
		result.Note = "Access denied reading " + strings.Join(denied, ", ")
	} else if result.State == "unknown" {
		result.Note = "timedatectl did not report synchronization"
	}
	return result
}

func timeSyncMarker() (time.Time, error) {
	info, err := os.Stat("/run/systemd/timesync/synchronized")
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

func accessDenied(output []byte, err error) bool {
	if errors.Is(err, os.ErrPermission) {
		return true
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return false
	}
	for _, diagnostic := range []string{string(output), string(exit.Stderr)} {
		diagnostic = strings.ToLower(diagnostic)
		for _, reason := range []string{"access denied", "accessdenied", "permission denied", "operation not permitted", "not authorised", "not authorized"} {
			if strings.Contains(diagnostic, reason) {
				return true
			}
		}
	}
	return false
}

func command(ctx context.Context, name string, args ...string) ([]byte, error) {
	for _, dir := range []string{"/usr/bin", "/bin", "/usr/sbin", "/sbin"} {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode()&0111 != 0 {
			cmd := exec.CommandContext(ctx, path, args...)
			cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C", "TZ=UTC", "SYSTEMD_COLORS=0"}
			return cmd.Output()
		}
	}
	return nil, fmt.Errorf("%s is unavailable", name)
}

func parseChrony(tracking, sources string, result status, now time.Time) status {
	result.Provider = "chrony"
	values := map[string]string{}
	for line := range strings.SplitSeq(tracking, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok {
			values[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	switch strings.ToLower(values["Leap status"]) {
	case "normal", "insert second", "delete second":
		result.State = "synchronized"
	case "not synchronised", "not synchronized":
		result.State = "unsynchronized"
	}
	if strings.EqualFold(values["Reference ID"], "7F7F0101") {
		result.State = "local-only"
	}
	if _, rest, ok := strings.Cut(values["Reference ID"], " ("); ok {
		result.Source = strings.TrimSuffix(rest, ")")
	}
	if result.State == "synchronized" {
		for line := range strings.SplitSeq(sources, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 5 || len(fields[0]) != 2 || fields[0][1] != '*' {
				continue
			}
			result.Source = fields[1]
			if _, err := strconv.ParseUint(fields[4], 8, 8); err == nil {
				result.ReachOctal = fields[4]
			}
			break
		}
	}
	system := strings.Fields(values["System time"])
	if len(system) >= 3 {
		offset := parseNumber(system[0])
		if offset != nil {
			switch system[2] {
			case "slow":
				*offset = -math.Abs(*offset)
				result.OffsetDirection = "slow"
			case "fast":
				*offset = math.Abs(*offset)
				result.OffsetDirection = "fast"
			}
			result.OffsetSeconds = offset
		}
	}
	if fields := strings.Fields(values["Last offset"]); len(fields) > 0 {
		result.LastOffsetSeconds = parseNumber(fields[0])
	}
	if update, err := time.Parse("Mon Jan 2 15:04:05 2006", strings.Join(strings.Fields(values["Ref time (UTC)"]), " ")); err == nil && update.After(time.Unix(0, 0)) {
		result.setUpdate(update, now)
	}
	return result
}

func parseNumber(raw string) *float64 {
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return nil
	}
	return &n
}

func (s *status) setUpdate(stamp, now time.Time) {
	utc := stamp.UTC()
	s.LastUpdate = &utc
	if !now.Before(utc) {
		age := now.Sub(utc).Seconds()
		s.SampleAgeSeconds = &age
	}
}
