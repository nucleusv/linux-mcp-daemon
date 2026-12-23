package performance

import (
	"encoding/json"
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

type interval struct {
	End     time.Time        `json:"ended_at" yaml:"ended_at"`
	Elapsed float64          `json:"elapsed_seconds" yaml:"elapsed_seconds"`
	Devices []map[string]any `json:"devices" yaml:"devices"`
}

func sample(p PerformanceArgs) (string, error) {
	count, delay := 1, 1
	if p.Count != nil {
		count = *p.Count
	}
	if p.IntervalSeconds != nil {
		delay = *p.IntervalSeconds
	}
	if count < 1 || count > 10 || delay < 1 || delay > 10 || count*delay > 20 {
		return "", fmt.Errorf("count and interval_seconds must each be 1..10 and their product at most 20")
	}
	before, err := readStats(p.Device)
	if err != nil {
		return "", err
	}
	if p.Device != "" && len(before) == 0 {
		return "", fmt.Errorf("no such block device %q", p.Device)
	}
	start := time.Now()
	samples := make([]interval, 0, count)
	for range count {
		time.Sleep(time.Duration(delay) * time.Second)
		after, err := readStats(p.Device)
		if err != nil {
			return "", err
		}
		end := time.Now()
		elapsed := end.Sub(start).Seconds()
		samples = append(samples, interval{end.UTC(), elapsed, compare(before, after, elapsed)})
		before, start = after, end
	}
	result := map[string]any{"samples": samples}
	if p.OutputFormat == "yaml" {
		out, err := yaml.Marshal(result)
		return string(out), err
	}
	out, err := json.Marshal(result)
	return string(out), err
}

func compare(before, after []DeviceStat, elapsed float64) []map[string]any {
	latest := map[string]DeviceStat{}
	for _, d := range after {
		latest[d.DeviceName] = d
	}
	rows := make([]map[string]any, 0, len(before))
	for _, a := range before {
		b, ok := latest[a.DeviceName]
		row := map[string]any{"device_name": a.DeviceName}
		rows = append(rows, row)
		if !ok {
			row["status"] = "missing"
			continue
		}
		delete(latest, a.DeviceName)
		if a.Minor != b.Minor || a.Major != b.Major || b.ReadsCompleted < a.ReadsCompleted || b.WritesCompleted < a.WritesCompleted || b.SectorsRead < a.SectorsRead || b.SectorsWritten < a.SectorsWritten || b.TimeReadingMs < a.TimeReadingMs || b.TimeWritingMs < a.TimeWritingMs {
			row["status"] = "reset"
			continue
		}
		reads, writes := b.ReadsCompleted-a.ReadsCompleted, b.WritesCompleted-a.WritesCompleted
		row["reads_per_second"] = float64(reads) / elapsed
		row["writes_per_second"] = float64(writes) / elapsed
		row["read_bytes_per_second"] = float64(b.SectorsRead-a.SectorsRead) * 512 / elapsed
		row["write_bytes_per_second"] = float64(b.SectorsWritten-a.SectorsWritten) * 512 / elapsed
		row["mean_read_ms"], row["mean_write_ms"] = nil, nil
		if reads > 0 {
			row["mean_read_ms"] = float64(b.TimeReadingMs-a.TimeReadingMs) / float64(reads)
		}
		if writes > 0 {
			row["mean_write_ms"] = float64(b.TimeWritingMs-a.TimeWritingMs) / float64(writes)
		}
	}
	for _, d := range after {
		if _, ok := latest[d.DeviceName]; ok {
			rows = append(rows, map[string]any{"device_name": d.DeviceName, "status": "new"})
		}
	}
	return rows
}
