package rpc

import (
	"encoding/json"
	"testing"
)

func TestAuthorizeTransformChecksBothPaths(t *testing.T) {
	allowed := []string{"/fixtures"}
	for _, test := range []string{
		`{"source":"/outside/source","destination":"/fixtures/dest"}`,
		`{"source":"/fixtures/source","destination":"/fixtures/../outside/dest"}`,
		`{"source":"/fixtures/source","destination":"relative"}`,
	} {
		if _, err := authorizeTransformPaths(json.RawMessage(test), allowed, "source"); err == nil {
			t.Errorf("authorized %s", test)
		}
	}
	got, err := authorizeTransformPaths(json.RawMessage(`{"source":"/fixtures/a/../source","destination":"/fixtures/dest"}`), allowed, "source")
	if err != nil {
		t.Fatal(err)
	}
	var worker struct {
		Source   string
		NoFollow bool `json:"_no_follow"`
	}
	if err := json.Unmarshal(got, &worker); err != nil {
		t.Fatal(err)
	}
	if worker.Source != "/fixtures/source" || !worker.NoFollow {
		t.Fatalf("unexpected worker arguments %s", got)
	}
}
