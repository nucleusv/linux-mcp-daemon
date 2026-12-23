package packages

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestParseUpgradable(t *testing.T) {
	tests := []struct {
		name    string
		manager string
		listing string
		want    []upgrade
	}{
		{
			name:    "APT update suites and version epoch",
			manager: "apt",
			listing: "Listing...\nlibcurl4:amd64/noble-updates,noble-security 1:8.5.0-2ubuntu10.3 amd64 [upgradable from: 1:8.5.0-2ubuntu10.2]\n",
			want:    []upgrade{{Package: "libcurl4", Architecture: "amd64", Installed: "1:8.5.0-2ubuntu10.2", Candidate: "1:8.5.0-2ubuntu10.3", Repository: "noble-updates,noble-security"}},
		},
		{
			name:    "APK revisions and numeric package name segments",
			manager: "apk",
			listing: "gcc-13-base-13.2.1_git20240309-r1 x86_64 {gcc} (GPL-3.0-only) [upgradable from: gcc-13-base-13.2.1_git20240309-r0]\n",
			want:    []upgrade{{Package: "gcc-13-base", Architecture: "x86_64", Installed: "13.2.1_git20240309-r0", Candidate: "13.2.1_git20240309-r1"}},
		},
		{name: "APT no updates", manager: "apt", listing: "Listing... Done\n", want: []upgrade{}},
		{name: "APK no updates", manager: "apk", want: []upgrade{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseUpgradable(test.manager, test.listing)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Fatalf("parseUpgradable() = %+v, %v, want %+v", got, err, test.want)
			}
		})
	}
}

func TestUnexpectedUpgradeOutputDoesNotLookLikeNoUpdates(t *testing.T) {
	for _, manager := range []string{"apt", "apk"} {
		if _, err := parseUpgradable(manager, "unknown package manager format\n"); err == nil {
			t.Errorf("%s unexpectedly accepted invalid output", manager)
		}
	}
}

func TestCacheAgeReportsOldestExistingIndex(t *testing.T) {
	dir := t.TempDir()
	now := time.Unix(1_800_000_000, 0)
	oldest := filepath.Join(dir, "old_Packages")
	newest := filepath.Join(dir, "new_Packages")
	missing := filepath.Join(dir, "missing_Packages")
	if age := cachedIndexAge(missing, now); age != nil {
		t.Fatalf("expected unknown age for missing index, got %d", *age)
	}
	for _, index := range []struct {
		path string
		age  time.Duration
	}{{oldest, 7 * 24 * time.Hour}, {newest, time.Hour}} {
		if err := os.WriteFile(index.path, []byte("cached fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(index.path, now, now.Add(-index.age)); err != nil {
			t.Fatal(err)
		}
	}
	age := cachedIndexAge(newest+"\n"+missing+"\n"+oldest+"\n", now)
	if age == nil || *age != 7*24*60*60 {
		t.Fatalf("expected seven-day-old cache, got %v", age)
	}
}
