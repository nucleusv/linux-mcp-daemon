package journal_control

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
)

func TestJournalctl(t *testing.T) {
	args := JournalControlArgs{Lines: 1}
	argsJSON, _ := json.Marshal(args)
	_, err := JournalControl(argsJSON)
	if err != nil {
		t.Logf("Journalctl failed (maybe systemd not running in test env): %v", err)
	}
}

func TestSearchJournalMessage(t *testing.T) {
	var src strings.Builder
	for range 101 {
		src.WriteString("{\"MESSAGE\":\"ready\",\"__CURSOR\":\"a.b\"}\n")
	}
	src.WriteString("{\"MESSAGE\":\"warn A.B\",\"__CURSOR\":\"last\"}\n")
	needle := "a.b"
	match, err := textmatch.Compile(&needle, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	raw, partial, err := readMatches(strings.NewReader(src.String()), match, false, 20)
	if err != nil || partial {
		t.Fatalf("partial=%v err=%v", partial, err)
	}
	var got struct {
		Entries []journalEntry
		Scanned int
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 1 || got.Entries[0].Cursor != "last" || got.Scanned != 102 {
		t.Fatal(raw)
	}
	pattern := `(?i)^warn a\.b$`
	match, err = textmatch.Compile(nil, &pattern, false)
	if err != nil {
		t.Fatal(err)
	}
	result, _, err := readMatches(strings.NewReader(src.String()), match, false, 20)
	if err != nil || result != raw {
		t.Fatalf("regex search: %s, %v", result, err)
	}
}
