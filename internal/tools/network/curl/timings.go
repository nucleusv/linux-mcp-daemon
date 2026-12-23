package curl

import (
	"crypto/tls"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

type hopTiming struct {
	StatusCode  int      `json:"status_code"`
	DNSMS       *float64 `json:"dns_ms"`
	ConnectMS   *float64 `json:"connect_ms"`
	TLSMS       *float64 `json:"tls_ms"`
	FirstByteMS *float64 `json:"first_byte_ms"`
	TotalMS     float64  `json:"total_ms"`
}

type hopTrace struct {
	mu                              sync.Mutex
	start, dns, tls                 time.Time
	connecting                      map[string]time.Time
	reused                          bool
	dnsMS, connectMS, tlsMS, byteMS *float64
}

func (h *hopTrace) attach(req *http.Request) *http.Request {
	h.connecting = make(map[string]time.Time)
	trace := &httptrace.ClientTrace{
		GetConn: func(string) {
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.start.IsZero() {
				h.start = time.Now()
			}
		},
		DNSStart: func(httptrace.DNSStartInfo) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.dns = time.Now()
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			h.mu.Lock()
			defer h.mu.Unlock()
			if info.Err == nil && !h.dns.IsZero() {
				h.dnsMS = measuredMS(h.dns)
			}
		},
		ConnectStart: func(network, address string) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.connecting[network+" "+address] = time.Now()
		},
		ConnectDone: func(network, address string, err error) {
			h.mu.Lock()
			defer h.mu.Unlock()
			if started, ok := h.connecting[network+" "+address]; err == nil && ok && h.connectMS == nil {
				h.connectMS = measuredMS(started)
			}
		},
		TLSHandshakeStart: func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.tls = time.Now()
		},
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			h.mu.Lock()
			defer h.mu.Unlock()
			if err == nil && !h.tls.IsZero() {
				h.tlsMS = measuredMS(h.tls)
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.reused = info.Reused
		},
		GotFirstResponseByte: func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.byteMS == nil {
				h.byteMS = measuredMS(h.start)
			}
		},
	}
	return req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
}

func (h *hopTrace) result(status int) hopTiming {
	h.mu.Lock()
	defer h.mu.Unlock()
	result := hopTiming{StatusCode: status, FirstByteMS: h.byteMS, TotalMS: *measuredMS(h.start)}
	if !h.reused {
		result.DNSMS, result.ConnectMS, result.TLSMS = h.dnsMS, h.connectMS, h.tlsMS
	}
	return result
}

func measuredMS(start time.Time) *float64 {
	ms := float64(time.Since(start)) / float64(time.Millisecond)
	return &ms
}
