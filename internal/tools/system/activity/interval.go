package activity

import (
	"maps"
	"slices"
)

var cpuCategories = []string{"user", "nice", "system", "idle", "iowait", "irq", "softirq", "steal", "guest", "guest_nice"}

func interval(view string, before, after snapshot, elapsed float64) map[string]any {
	out := map[string]any{"elapsed_seconds": elapsed}
	if len(after.unavailable) > 0 {
		out["unavailable_sources"] = after.unavailable
	}
	if len(before.unavailable) > 0 && (view == "vmstat" || view == "cpu" || view == "paging" || view == "network") {
		out["unavailable_baseline_sources"] = before.unavailable
	}
	if view == "vmstat" || view == "cpu" {
		cpu, state := cpuPercent(before.cpu, after.cpu)
		out["cpu_status"] = state
		if cpu != nil {
			out["cpu_percent"] = cpu
		}
	}
	if view == "load" || view == "vmstat" {
		maps.Copy(out, after.load)
		copyCounter(out, after.status, "procs_running", "runnable_tasks", 1)
		copyCounter(out, after.status, "procs_blocked", "blocked_tasks", 1)
	}
	if view == "memory" || view == "vmstat" {
		addMemory(out, after.memory)
	}
	var resets []string
	if view == "paging" || view == "vmstat" {
		for _, field := range []struct {
			source, target string
			scale          float64
		}{
			{"pswpin", "swap_in_pages_per_second", 1},
			{"pswpout", "swap_out_pages_per_second", 1},
			{"pgpgin", "block_read_bytes_per_second", 1024},
			{"pgpgout", "block_write_bytes_per_second", 1024},
			{"pgfault", "page_faults_per_second", 1},
			{"pgmajfault", "major_page_faults_per_second", 1},
		} {
			if addRate(out, before.paging, after.paging, field.source, field.target, elapsed, field.scale) {
				resets = append(resets, field.target)
			}
		}
	}
	if view == "vmstat" {
		if addRate(out, before.status, after.status, "intr", "interrupts_per_second", elapsed, 1) {
			resets = append(resets, "interrupts_per_second")
		}
		if addRate(out, before.status, after.status, "ctxt", "context_switches_per_second", elapsed, 1) {
			resets = append(resets, "context_switches_per_second")
		}
	}
	if len(resets) > 0 {
		out["counter_resets"] = resets
	}
	if view == "network" && before.network != nil && after.network != nil {
		out["interfaces"] = interfaceDiff(before.network, after.network, elapsed)
	}
	return out
}

func cpuPercent(before, after []uint64) (map[string]float64, string) {
	if len(before) == 0 || len(after) == 0 {
		return nil, "unavailable"
	}
	n := min(len(before), len(after))
	deltas := make([]uint64, n)
	for i := range n {
		if after[i] < before[i] {
			return nil, "reset"
		}
		deltas[i] = after[i] - before[i]
	}
	// Linux also includes guest ticks in the user and nice counters.
	for i := 8; i < n; i++ {
		if deltas[i-8] < deltas[i] {
			return nil, "reset"
		}
		deltas[i-8] -= deltas[i]
	}
	var total float64
	for _, delta := range deltas {
		total += float64(delta)
	}
	if total == 0 {
		return nil, "no_ticks"
	}
	out := make(map[string]float64, n)
	for i, n := range deltas {
		out[cpuCategories[i]] = float64(n) * 100 / total
	}
	return out, "available"
}

func addMemory(out map[string]any, values counters) {
	for _, field := range []struct{ source, target string }{
		{"MemTotal", "memory_total_bytes"},
		{"MemFree", "memory_free_bytes"},
		{"MemAvailable", "memory_available_bytes"},
		{"Buffers", "buffers_bytes"},
		{"Cached", "cached_bytes"},
		{"SReclaimable", "reclaimable_slab_bytes"},
		{"SwapTotal", "swap_total_bytes"},
		{"SwapFree", "swap_free_bytes"},
	} {
		copyCounter(out, values, field.source, field.target, 1024)
	}
	used(out, values, "MemTotal", "MemAvailable", "memory_used_bytes")
	used(out, values, "SwapTotal", "SwapFree", "swap_used_bytes")
}

func used(out map[string]any, values counters, total, unused, target string) {
	n, hasTotal := values[total]
	left, hasUnused := values[unused]
	if hasTotal && hasUnused && n >= left {
		out[target] = (n - left) * 1024
	}
}

func copyCounter(out map[string]any, values counters, source, target string, scale uint64) {
	if value, ok := values[source]; ok {
		out[target] = value * scale
	}
}

// addRate returns true when the counter exists in both snapshots but fell.
func addRate(out map[string]any, before, after counters, source, target string, elapsed, scale float64) bool {
	a, hadCounter := before[source]
	b, hasCounter := after[source]
	if !hadCounter || !hasCounter {
		return false
	}
	if b < a {
		return true
	}
	out[target] = float64(b-a) * scale / elapsed
	return false
}

func interfaceDiff(before, after map[string]counters, elapsed float64) []map[string]any {
	names := slices.AppendSeq(slices.Collect(maps.Keys(before)), maps.Keys(after))
	slices.Sort(names)
	names = slices.Compact(names)
	rows := make([]map[string]any, 0, len(names))
	for _, name := range names {
		a, seenBefore := before[name]
		b, seenAfter := after[name]
		row := map[string]any{"interface": name}
		switch {
		case !seenBefore:
			row["status"] = "new"
		case !seenAfter:
			row["status"] = "missing"
		default:
			var resets []string
			for _, key := range interfaceFields {
				if addRate(row, a, b, key, key, elapsed, 1) {
					resets = append(resets, key)
				}
			}
			if len(resets) > 0 {
				row["status"] = "reset"
				row["counter_resets"] = resets
			} else {
				row["status"] = "available"
			}
		}
		rows = append(rows, row)
	}
	return rows
}
