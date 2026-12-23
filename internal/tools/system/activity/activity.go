// Package activity samples Linux counters and gauges for the duration of a call.
package activity

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/tools/disks/performance"
)

type request struct {
	View            string `json:"view"`
	Count           *int   `json:"count"`
	IntervalSeconds *int   `json:"interval_seconds"`
}

type report struct {
	View    string          `json:"view"`
	Scope   string          `json:"scope"`
	Samples json.RawMessage `json:"samples"`
}

var viewSources = map[string][]string{
	"vmstat":  {"stat", "meminfo", "vmstat"},
	"cpu":     {"stat"},
	"load":    {"stat", "loadavg"},
	"memory":  {"meminfo"},
	"paging":  {"vmstat"},
	"disk":    {"diskstats"},
	"network": {"net/dev"},
}

// Sample returns JSON containing one result for each elapsed interval.
func Sample(args []byte) (string, error) {
	params, count, delay, err := parseRequest(args)
	if err != nil {
		return "", err
	}
	out := report{View: params.View, Scope: "worker procfs"}
	if params.View == "disk" {
		// Keep device filtering, reset handling and units identical to disks/performance.
		raw, err := performance.Performance(fmt.Appendf(nil, `{"count":%d,"interval_seconds":%d,"output_format":"json"}`, count, delay))
		if err != nil {
			return "", err
		}
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			return "", err
		}
	} else {
		if params.View == "network" {
			out.Scope = "worker network namespace"
		}
		out.Samples, err = json.Marshal(collect(params.View, os.DirFS("/proc"), count, time.Duration(delay)*time.Second))
		if err != nil {
			return "", err
		}
	}
	data, err := json.Marshal(out)
	return string(data), err
}

func parseRequest(args []byte) (request, int, int, error) {
	var params request
	if len(args) != 0 {
		if err := json.Unmarshal(args, &params); err != nil {
			return params, 0, 0, fmt.Errorf("invalid arguments: %w", err)
		}
	}
	if params.View == "" {
		params.View = "vmstat"
	}
	if _, ok := viewSources[params.View]; !ok {
		return params, 0, 0, fmt.Errorf("view must be vmstat, cpu, load, memory, paging, disk or network")
	}
	count, delay := 1, 1
	if params.Count != nil {
		count = *params.Count
	}
	if params.IntervalSeconds != nil {
		delay = *params.IntervalSeconds
	}
	if count < 1 || count > 10 || delay < 1 || delay > 10 || count*delay > 20 {
		return params, 0, 0, fmt.Errorf("count and interval_seconds must each be 1..10 and their product at most 20")
	}
	return params, count, delay, nil
}

func collect(view string, proc fs.FS, count int, delay time.Duration) []map[string]any {
	before := readSnapshot(proc, view)
	start := time.Now()
	samples := make([]map[string]any, 0, count)
	for range count {
		time.Sleep(delay)
		after := readSnapshot(proc, view)
		end := time.Now()
		sample := interval(view, before, after, end.Sub(start).Seconds())
		sample["ended_at"] = end.UTC()
		samples = append(samples, sample)
		before, start = after, end
	}
	return samples
}
