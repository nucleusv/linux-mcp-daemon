package timesync

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestChronyClocksAndReach(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	raw := `Reference ID : CB00710F (192.0.2.15)
Ref time (UTC) : Mon Dec 21 14:59:20 2026
System time : 0.000006523 seconds slow of NTP time
Last offset : +0.000006747 seconds
Leap status : Normal
`
	got := parseChrony(raw, "^* 192.0.2.15 2 6 377 15", status{State: "unknown"}, now)
	if got.State != "synchronized" || got.Source != "192.0.2.15" || got.ReachOctal != "377" || got.OffsetDirection != "slow" {
		t.Fatalf("%+v", got)
	}
	if got.OffsetSeconds == nil || *got.OffsetSeconds != -0.000006523 || got.LastOffsetSeconds == nil || *got.LastOffsetSeconds != 0.000006747 {
		t.Fatalf("offset fields: %+v", got)
	}
	if got.LastUpdate == nil || got.SampleAgeSeconds == nil || *got.SampleAgeSeconds != 40 {
		t.Fatalf("sample age fields: %+v", got)
	}
}

const (
	chronyTracking = "chronyc -n tracking"
	chronySources  = "chronyc -n sources"
	timesyncActive = "systemctl is-active --quiet systemd-timesyncd.service"
	timesyncSource = "timedatectl show-timesync --property=ServerName --value"
	timesyncState  = "timedatectl show --property=NTPSynchronized --value"
)

type queryFixture struct {
	call   string
	output string
	err    error
}

func collectFixture(t *testing.T, replies []queryFixture, marker func() (time.Time, error), now time.Time) status {
	t.Helper()
	var queries int
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		call := strings.Join(append([]string{name}, args...), " ")
		if queries == len(replies) || replies[queries].call != call {
			t.Fatalf("unexpected command %q", call)
		}
		reply := replies[queries]
		queries++
		return []byte(reply.output), reply.err
	}
	result := collect(t.Context(), run, func() (time.Time, error) {
		if marker == nil {
			t.Fatal("read the timesyncd marker without an active service")
		}
		return marker()
	}, func() time.Time { return now })
	if queries != len(replies) {
		t.Fatalf("read %d of %d expected commands", queries, len(replies))
	}
	return result
}

func TestCollectChronyTrackingAndSources(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	tracking := `Reference ID : C0000214 (192.0.2.20)
Ref time (UTC) : Mon Dec 21 14:58:30 2026
System time : 0.000000400 seconds fast of NTP time
Last offset : -0.000000015 seconds
Leap status : Normal
`
	sources := `MS Name/IP address         Stratum Poll Reach LastRx Last sample
===============================================================================
^? 192.0.2.22                    2   6     0     -     +0ns[   +0ns] +/-    0ns
^+ 192.0.2.21                    1   6   376    17     +4ns[   +4ns] +/-   12us
^* 192.0.2.20                    1   6   377    12     -2ns[   -2ns] +/-    8us
`
	got := collectFixture(t, []queryFixture{{call: chronyTracking, output: tracking}, {call: chronySources, output: sources}}, nil, now)
	if got.Provider != "chrony" || got.State != "synchronized" || got.Source != "192.0.2.20" || got.ReachOctal != "377" || got.Note != "" {
		t.Fatalf("unexpected provider or source: %+v", got)
	}
	if got.OffsetSeconds == nil || *got.OffsetSeconds != 0.0000004 || got.OffsetDirection != "fast" || got.LastOffsetSeconds == nil || *got.LastOffsetSeconds != -0.000000015 {
		t.Fatalf("unexpected offsets: %+v", got)
	}
	if got.SampleAgeSeconds == nil || *got.SampleAgeSeconds != 90 {
		t.Fatalf("unexpected measurement age: %+v", got)
	}
}

func TestCollectTimeSyncd(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	stamp := now.Add(-17 * time.Second)
	got := collectFixture(t, []queryFixture{
		{call: chronyTracking, err: os.ErrNotExist},
		{call: timesyncActive},
		{call: timesyncSource, output: "ntp.example.test\n"},
		{call: timesyncState, output: "yes\n"},
	}, func() (time.Time, error) { return stamp, nil }, now)
	if got.Provider != "systemd-timesyncd" || got.State != "synchronized" || got.Source != "ntp.example.test" || got.Note != "" {
		t.Fatalf("unexpected timesyncd state: %+v", got)
	}
	if got.LastUpdate == nil || !got.LastUpdate.Equal(stamp) || got.SampleAgeSeconds == nil || *got.SampleAgeSeconds != 17 || got.OffsetSeconds != nil {
		t.Fatalf("unexpected timesyncd measurement: %+v", got)
	}
}

func TestCollectTimeSyncdUnsynchronizedWithoutMarker(t *testing.T) {
	got := collectFixture(t, []queryFixture{
		{call: chronyTracking, err: os.ErrNotExist},
		{call: timesyncActive},
		{call: timesyncSource},
		{call: timesyncState, output: "no\n"},
	}, func() (time.Time, error) { return time.Time{}, os.ErrNotExist }, time.Now())
	if got.State != "unsynchronized" || got.Source != "" || got.LastUpdate != nil || got.SampleAgeSeconds != nil || got.Note != "" {
		t.Fatalf("unexpected time state without a marker: %+v", got)
	}
}

func TestCollectUnavailableOrDenied(t *testing.T) {
	t.Run("no active provider", func(t *testing.T) {
		got := collectFixture(t, []queryFixture{
			{call: chronyTracking, err: os.ErrNotExist},
			{call: timesyncActive, err: &exec.ExitError{}},
		}, nil, time.Now())
		if got.Provider != "unknown" || got.State != "unknown" || !strings.Contains(got.Note, "No supported time provider") {
			t.Fatalf("unexpected absent provider state: %+v", got)
		}
	})
	t.Run("no access to provider", func(t *testing.T) {
		got := collectFixture(t, []queryFixture{
			{call: chronyTracking, output: "501 Not authorised\n", err: &exec.ExitError{}},
			{call: timesyncActive, err: os.ErrNotExist},
		}, nil, time.Now())
		if got.Provider != "unknown" || got.State != "unknown" || !strings.Contains(got.Note, "Access denied") {
			t.Fatalf("provider authorization failure was lost: %+v", got)
		}
	})
	t.Run("chrony sources denied", func(t *testing.T) {
		got := collectFixture(t, []queryFixture{
			{call: chronyTracking, output: "Reference ID : C0000214 (192.0.2.20)\nLeap status : Normal\n"},
			{call: chronySources, err: os.ErrPermission},
		}, nil, time.Now())
		if got.Provider != "chrony" || got.State != "synchronized" || got.Source != "192.0.2.20" || got.ReachOctal != "" || !strings.Contains(got.Note, "Access denied") {
			t.Fatalf("unexpected partial chrony result: %+v", got)
		}
	})
	t.Run("timesyncd readings denied", func(t *testing.T) {
		denied := &exec.ExitError{Stderr: []byte("Failed to get properties: Access denied\n")}
		got := collectFixture(t, []queryFixture{
			{call: chronyTracking, err: os.ErrNotExist},
			{call: timesyncActive},
			{call: timesyncSource, err: denied},
			{call: timesyncState, err: denied},
		}, func() (time.Time, error) { return time.Time{}, os.ErrPermission }, time.Now())
		if got.Provider != "systemd-timesyncd" || got.State != "unknown" || got.LastUpdate != nil || !strings.Contains(got.Note, "Access denied") || !strings.Contains(got.Note, "last successful synchronization") {
			t.Fatalf("unexpected denied readings: %+v", got)
		}
	})
}

func TestChronyLocalAndUnsynchronized(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"Reference ID : 7F7F0101\nLeap status : Normal", "local-only"},
		{"Reference ID : 00000000\nLeap status : Not synchronised", "unsynchronized"},
		{"Leap status : invalid value", "unknown"},
	} {
		found := parseChrony(tc.input, "", status{State: "unknown"}, time.Now())
		if found.State != tc.want {
			t.Errorf("got %s, want %s", found.State, tc.want)
		}
	}
}
