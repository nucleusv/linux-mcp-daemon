package packages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"sort"
	"strings"
	"text/tabwriter"
	"time"
)

type upgrade struct {
	Package         string `json:"package"`
	Architecture    string `json:"architecture,omitempty"`
	Installed       string `json:"installed_version"`
	Candidate       string `json:"candidate_version"`
	Repository      string `json:"repository,omitempty"`
	CacheAgeSeconds *int64 `json:"cache_age_seconds,omitempty"`
}

type upgradeReport struct {
	Manager         string    `json:"manager"`
	CacheAgeSeconds *int64    `json:"cache_age_seconds,omitempty"`
	Packages        []upgrade `json:"packages"`
}

func listUpgradable(manager string, args GetPackagesArgs) (string, error) {
	if _, err := path.Match(args.Name, ""); err != nil {
		return "", fmt.Errorf("invalid name pattern %q: %w", args.Name, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	report := upgradeReport{Manager: manager, Packages: []upgrade{}}
	var listing string
	switch manager {
	case "dpkg":
		report.Manager = "apt"
		// Empty cache filenames disable APT's generated binary caches. The
		// listing still reads the downloaded indexes and normal APT policy.
		aptOptions := []string{"-o", "Dir::Cache::pkgcache=", "-o", "Dir::Cache::srcpkgcache="}
		targets, err := readPackageMetadata(ctx, "/usr/bin/apt-get", append(aptOptions,
			"indextargets", "--format", "$(FILENAME)", "Identifier: Packages")...)
		if err != nil {
			return "", err
		}
		report.CacheAgeSeconds = cachedIndexAge(targets, time.Now())
		if report.CacheAgeSeconds == nil {
			return "", fmt.Errorf("no cached APT package indexes found for the configured repositories")
		}
		listing, err = readPackageMetadata(ctx, "/usr/bin/apt", append(aptOptions,
			"list", "--upgradable")...)
		if err != nil {
			return "", err
		}
	case "apk":
		indexes, err := readPackageMetadata(ctx, "/sbin/apk", "--no-network", "version", "-I")
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(indexes) == "" {
			return "", fmt.Errorf("no cached APK repository indexes found")
		}
		listing, err = readPackageMetadata(ctx, "/sbin/apk", "--no-network", "list", "--upgradable")
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("upgradable package listing is unavailable for %s; supported caches are APT and APK", manager)
	}

	packages, err := parseUpgradable(report.Manager, listing)
	if err != nil {
		return "", err
	}
	for _, candidate := range packages {
		match, _ := path.Match(args.Name, candidate.Package)
		if args.Name == "" || match {
			candidate.CacheAgeSeconds = report.CacheAgeSeconds
			report.Packages = append(report.Packages, candidate)
		}
	}
	sort.SliceStable(report.Packages, func(i, j int) bool {
		a, b := report.Packages[i], report.Packages[j]
		if a.Package == b.Package {
			return a.Architecture < b.Architecture
		}
		return a.Package < b.Package
	})
	switch args.OutputFormat {
	case "json", "yaml", "table", "wide":
		encoded, err := json.Marshal(report)
		return string(encoded), err
	default:
		return formatUpgradable(report), nil
	}
}

func readPackageMetadata(ctx context.Context, executable string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s cache query timed out: %w", path.Base(executable), ctx.Err())
	}
	if err != nil {
		return "", fmt.Errorf("%s cache query failed: %w", path.Base(executable), err)
	}
	for line := range strings.SplitSeq(stderr.String(), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "W:") || strings.HasPrefix(line, "E:") ||
			(strings.HasPrefix(line, "WARNING:") && !strings.HasPrefix(line, "WARNING: apt does not have a stable CLI interface.")) {
			// Package manager errors can contain repository URLs with credentials.
			return "", fmt.Errorf("%s reported a problem reading cached repository metadata", path.Base(executable))
		}
	}
	return string(out), nil
}

// cachedIndexAge reports the oldest local index listed by APT. It is a
// file age, which need not equal the time of the most recent cache refresh.
func cachedIndexAge(targets string, now time.Time) *int64 {
	var oldest time.Time
	for target := range strings.SplitSeq(targets, "\n") {
		target = strings.TrimSpace(target)
		if !path.IsAbs(target) {
			continue
		}
		info, err := os.Stat(target)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			continue
		}
		if oldest.IsZero() || info.ModTime().Before(oldest) {
			oldest = info.ModTime()
		}
	}
	if oldest.IsZero() {
		return nil
	}
	age := max(0, int64(now.Sub(oldest)/time.Second))
	return &age
}

func parseUpgradable(manager, listing string) ([]upgrade, error) {
	candidates := []upgrade{}
	for line := range strings.SplitSeq(listing, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || (manager == "apt" && (line == "Listing..." || line == "Listing... Done")) {
			continue
		}
		head, tail, ok := strings.Cut(line, "[upgradable from:")
		old, closed := strings.CutSuffix(strings.TrimSpace(tail), "]")
		fields := strings.Fields(head)
		if !ok || !closed || len(strings.Fields(old)) != 1 || len(fields) < 2 {
			return nil, fmt.Errorf("unrecognized %s upgradable package output", manager)
		}
		old = strings.TrimSpace(old)
		switch manager {
		case "apt":
			name, repository, ok := strings.Cut(fields[0], "/")
			if !ok || name == "" || len(fields) != 3 {
				return nil, fmt.Errorf("unrecognized apt upgradable package output")
			}
			name, _, _ = strings.Cut(name, ":")
			candidates = append(candidates, upgrade{Package: name, Architecture: fields[2], Installed: old, Candidate: fields[1], Repository: repository})
		case "apk":
			name, installed := splitApkIdentifier(old)
			candidateName, version := splitApkIdentifier(fields[0])
			if name == "" || name != candidateName {
				return nil, fmt.Errorf("unrecognized apk package and version in upgradable output")
			}
			candidates = append(candidates, upgrade{Package: name, Architecture: fields[1], Installed: installed, Candidate: version})
		}
	}
	return candidates, nil
}

// APK package names may include digits and dashes. The version itself
// begins with a digit, and its only dash is the optional revision (-rN).
func splitApkIdentifier(identifier string) (name, version string) {
	lastDash := strings.LastIndexByte(identifier, '-')
	if lastDash < 1 || lastDash+1 >= len(identifier) {
		return "", ""
	}
	if strings.HasPrefix(identifier[lastDash+1:], "r") {
		lastDash = strings.LastIndexByte(identifier[:lastDash], '-')
	}
	if lastDash < 1 || identifier[lastDash+1] < '0' || identifier[lastDash+1] > '9' {
		return "", ""
	}
	return identifier[:lastDash], identifier[lastDash+1:]
}

func formatUpgradable(report upgradeReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d packages upgradable (%s, cached metadata)\n", len(report.Packages), report.Manager)
	if report.CacheAgeSeconds != nil {
		fmt.Fprintf(&b, "Oldest local package index: %ds old\n", *report.CacheAgeSeconds)
	}
	if len(report.Packages) != 0 {
		table := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
		fmt.Fprintln(table, "PACKAGE\tINSTALLED\tCANDIDATE\tARCH\tREPOSITORY")
		for _, p := range report.Packages {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", p.Package, p.Installed, p.Candidate, p.Architecture, p.Repository)
		}
		table.Flush()
	}
	return b.String()
}
