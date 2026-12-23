package activity

import (
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
)

type counters map[string]uint64

type snapshot struct {
	cpu         []uint64
	status      counters
	memory      counters
	paging      counters
	load        map[string]any
	network     map[string]counters
	unavailable map[string]string
}

func readSnapshot(proc fs.FS, view string) snapshot {
	result := snapshot{unavailable: map[string]string{}}
	for _, source := range viewSources[view] {
		raw, err := fs.ReadFile(proc, source)
		if err == nil {
			switch source {
			case "stat":
				result.status = parseCounters(string(raw))
				result.cpu = parseCPU(string(raw))
				if len(result.status) == 0 && result.cpu == nil {
					err = fmt.Errorf("no readable CPU or system counters")
				}
			case "meminfo":
				result.memory = parseCounters(string(raw))
				if len(result.memory) == 0 {
					err = fmt.Errorf("no readable memory fields")
				}
			case "vmstat":
				result.paging = parseCounters(string(raw))
				if len(result.paging) == 0 {
					err = fmt.Errorf("no readable paging counters")
				}
			case "loadavg":
				result.load = parseLoad(string(raw))
				if len(result.load) == 0 {
					err = fmt.Errorf("no readable load fields")
				}
			case "net/dev":
				result.network, err = parseNetwork(string(raw))
			}
		}
		if err != nil {
			result.unavailable["/proc/"+source] = err.Error()
		}
	}
	return result
}

func parseCounters(data string) counters {
	out := make(counters)
	for line := range strings.SplitSeq(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if n, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
			out[strings.TrimSuffix(fields[0], ":")] = n
		}
	}
	return out
}

func parseCPU(data string) []uint64 {
	for line := range strings.SplitSeq(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "cpu" {
			continue
		}
		if len(fields) < 5 {
			return nil
		}
		ticks := make([]uint64, min(len(fields)-1, len(cpuCategories)))
		for i := range ticks {
			n, err := strconv.ParseUint(fields[i+1], 10, 64)
			if err != nil {
				return nil
			}
			ticks[i] = n
		}
		return ticks
	}
	return nil
}

func parseLoad(data string) map[string]any {
	out := map[string]any{}
	fields := strings.Fields(data)
	if len(fields) < 4 {
		return out
	}
	for i, key := range []string{"load_1m", "load_5m", "load_15m"} {
		if avg, err := strconv.ParseFloat(fields[i], 64); err == nil && !math.IsInf(avg, 0) && !math.IsNaN(avg) && avg >= 0 {
			out[key] = avg
		}
	}
	if _, total, ok := strings.Cut(fields[3], "/"); ok {
		if n, err := strconv.ParseUint(total, 10, 64); err == nil {
			out["total_tasks"] = n
		}
	}
	return out
}

var interfaceFields = []string{
	"rx_bytes_per_second", "rx_packets_per_second", "rx_errors_per_second", "rx_dropped_per_second",
	"tx_bytes_per_second", "tx_packets_per_second", "tx_errors_per_second", "tx_dropped_per_second",
}

func parseNetwork(data string) (map[string]counters, error) {
	lines := strings.SplitN(data, "\n", 3)
	if len(lines) < 3 {
		return nil, fmt.Errorf("missing interface table")
	}
	out := map[string]counters{}
	for line := range strings.SplitSeq(lines[2], "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rawName, rawCounters, ok := strings.Cut(line, ":")
		fields := strings.Fields(rawCounters)
		name := strings.TrimSpace(rawName)
		if !ok || name == "" || len(fields) < 16 {
			return nil, fmt.Errorf("malformed interface counter row")
		}
		entry := make(counters, len(interfaceFields))
		for i, field := range interfaceFields {
			index := i
			if i >= 4 {
				index += 4
			}
			n, err := strconv.ParseUint(fields[index], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("malformed counter for interface %q: %w", name, err)
			}
			entry[field] = n
		}
		out[name] = entry
	}
	return out, nil
}
