package lvm

import (
	"encoding/json"
	"os"
	"testing"
)

func TestReportFixtures(t *testing.T) {
	for name, fields := range reports {
		row := map[string]string{}
		for _, field := range fields {
			row[field.source] = "123"
		}
		data, _ := json.Marshal(map[string]any{"report": []any{map[string]any{name[:2]: []any{row}}}})
		got, err := decode(name, data, "test warning")
		if err != nil {
			t.Fatal(err)
		}
		var r map[string]json.RawMessage
		if err = json.Unmarshal([]byte(got), &r); err != nil {
			t.Fatal(err)
		}
		var rows []map[string]any
		if err = json.Unmarshal(r[name], &rows); err != nil || len(rows) != 1 || rows[0]["size_bytes"] != float64(123) || r["warning"] == nil {
			t.Fatalf("%s: %s", name, got)
		}
	}
}
func TestMissingExecutable(t *testing.T) {
	_, _, err := locate("vgs", func(string) (os.FileInfo, error) { return nil, os.ErrNotExist })
	if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
