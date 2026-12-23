package curl

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTimings(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/start" {
			w.Header().Set("Location", "/finish")
			w.WriteHeader(http.StatusFound)
			return
		}
		time.Sleep(40 * time.Millisecond)
		_, _ = io.WriteString(w, "healthy")
	}))
	defer server.Close()
	call := func(opts string) string {
		t.Helper()
		got, err := Curl([]byte(`{"url":"` + server.URL + `/start","insecure":true` + opts + `}`))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if untimed := call(""); strings.Contains(untimed, `"timings"`) {
		t.Fatalf("unexpected timing field: %s", untimed)
	}
	var response CurlResponse
	if err := json.Unmarshal([]byte(call(`,"timings":true`)), &response); err != nil {
		t.Fatal(err)
	}
	if response.Body != "healthy" || len(response.Timings) != 2 {
		t.Fatalf("expected a redirect and final body: %+v", response)
	}
	redirect, final := response.Timings[0], response.Timings[1]
	if redirect.StatusCode != http.StatusFound || redirect.DNSMS != nil || redirect.ConnectMS == nil || redirect.TLSMS == nil {
		t.Errorf("first request should open TCP and TLS to an IP literal: %+v", redirect)
	}
	if final.StatusCode != http.StatusOK || final.FirstByteMS == nil || *final.FirstByteMS < 35 || final.TotalMS < *final.FirstByteMS {
		t.Errorf("final request should include the server delay: %+v", final)
	}
	if final.ConnectMS != nil || final.DNSMS != nil || final.TLSMS != nil {
		t.Errorf("redirect should reuse the established connection: %+v", final)
	}
	_, err := Curl([]byte(`{"url":"` + server.URL + `/start","timings":true,"_network_policy":{"deny_private":true}}`))
	if err == nil || !strings.Contains(err.Error(), "blocked by") {
		t.Fatalf("timed request should enforce the network policy: %v", err)
	}
}
