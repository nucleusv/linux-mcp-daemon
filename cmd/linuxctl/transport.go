package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	transportSSE        = "sse"
	transportStreamHTTP = "streamable-http"
)

func defaultTransport() string {
	return firstNonEmpty(os.Getenv("MCP_TRANSPORT"), transportSSE)
}

func validateTransport(selected string) error {
	switch selected {
	case transportSSE, transportStreamHTTP:
		return nil
	default:
		return fmt.Errorf("invalid transport %q: choose sse or streamable-http", selected)
	}
}

// transportURLs resolves the connection endpoint and its base URL. Legacy SSE
// uses that same base for the separate POST path announced by the server.
func transportURLs(server, selected string) (endpoint, base string, err error) {
	if err := validateTransport(selected); err != nil {
		return "", "", err
	}
	u, err := url.Parse(server)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", "", fmt.Errorf("server must be an HTTP or HTTPS URL without credentials, a query, or a fragment")
	}

	suffix, other, otherTransport := "/sse", "/mcp", transportStreamHTTP
	if selected == transportStreamHTTP {
		suffix, other, otherTransport = "/mcp", "/sse", transportSSE
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = strings.TrimRight(u.RawPath, "/")
	switch {
	case strings.HasSuffix(u.EscapedPath(), other):
		return "", "", fmt.Errorf("server endpoint %s requires --transport %s", other, otherTransport)
	case strings.HasSuffix(u.EscapedPath(), suffix):
		endpoint = u.String()
		u.Path = strings.TrimSuffix(u.Path, suffix)
		if u.RawPath != "" {
			u.RawPath = strings.TrimSuffix(u.RawPath, suffix)
		}
		return endpoint, u.String(), nil
	default:
		return u.String() + suffix, u.String(), nil
	}
}

// submitRPC sends a request once even if the server asks for a redirect. A
// mutation may already have taken effect by the time the client gets a reply.
func submitRPC(client *http.Client, req *http.Request) (*http.Response, error) {
	submitter := *client
	submitter.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req.GetBody = nil
	return submitter.Do(req)
}
