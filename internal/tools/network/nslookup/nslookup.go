package nslookup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// NslookupArgs defines the parameters for the network/nslookup tool.
type NslookupArgs struct {
	Timeout      int    `json:"timeout,omitempty"`
	Host         string `json:"host"`                    // Host is the hostname or IP to resolve. Required.
	RecordType   string `json:"record_type,omitempty"`   // RecordType specifies the DNS record type (e.g. A, TXT, MX, CNAME, NS). Defaults to ANY or standard A/AAAA.
	OutputFormat string `json:"output_format,omitempty"` // OutputFormat specifies the desired output format. Defaults to text.
}

type Record struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type NslookupResponse struct {
	Host    string   `json:"host"`
	Records []Record `json:"records"`
}

func Nslookup(argsJSON []byte) (string, error) {
	return lookup(argsJSON, net.DefaultResolver)
}

func lookup(argsJSON []byte, resolver *net.Resolver) (string, error) {
	args := NslookupArgs{Timeout: 5}
	if err := json.Unmarshal(argsJSON, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %v", err)
	}

	args.Host = strings.TrimSpace(args.Host)
	if args.Host == "" {
		return "", fmt.Errorf("host argument is required")
	}

	rtype := strings.ToUpper(strings.TrimSpace(args.RecordType))
	if rtype == "" {
		rtype = "ANY"
	}
	switch rtype {
	case "A", "AAAA", "CNAME", "TXT", "MX", "NS", "ANY":
	default:
		return "", fmt.Errorf("unsupported record type %q (A, AAAA, CNAME, TXT, MX, NS or ANY)", args.RecordType)
	}

	if args.Timeout < 1 || args.Timeout > 20 {
		return "", fmt.Errorf("timeout must be from 1 to 20 seconds")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(args.Timeout)*time.Second)
	defer cancel()
	results := []Record{}
	// A domain that doesn't exist fails every lookup with "no such host";
	// that's an error, not an empty answer.
	var notFound bool
	var lookupErr error
	note := func(err error) {
		if err == nil {
			return
		}
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			notFound = true
			return
		}
		lookupErr = err
	}

	// CNAME
	if rtype == "CNAME" || rtype == "ANY" {
		cname, err := resolver.LookupCNAME(ctx, args.Host)
		note(err)
		if err == nil && cname != "" {
			results = append(results, Record{Type: "CNAME", Value: cname})
		}
	}

	// A / AAAA (IPs)
	if rtype == "A" || rtype == "AAAA" || rtype == "ANY" {
		ips, err := resolver.LookupIP(ctx, "ip", args.Host)
		note(err)
		if err == nil {
			for _, ip := range ips {
				recordType := "A"
				if ip.To4() == nil {
					recordType = "AAAA"
				}
				if rtype == "ANY" || rtype == recordType {
					results = append(results, Record{Type: recordType, Value: ip.String()})
				}
			}
		}
	}

	// TXT
	if rtype == "TXT" || rtype == "ANY" {
		txts, err := resolver.LookupTXT(ctx, args.Host)
		note(err)
		if err == nil {
			for _, txt := range txts {
				results = append(results, Record{Type: "TXT", Value: txt})
			}
		}
	}

	// MX
	if rtype == "MX" || rtype == "ANY" {
		mxs, err := resolver.LookupMX(ctx, args.Host)
		note(err)
		if err == nil {
			for _, mx := range mxs {
				results = append(results, Record{Type: "MX", Value: fmt.Sprintf("%d %s", mx.Pref, mx.Host)})
			}
		}
	}

	// NS
	if rtype == "NS" || rtype == "ANY" {
		nss, err := resolver.LookupNS(ctx, args.Host)
		note(err)
		if err == nil {
			for _, ns := range nss {
				results = append(results, Record{Type: "NS", Value: ns.Host})
			}
		}
	}

	// Go reports a name that exists but has no records of the asked type
	// the same way as a name that doesn't exist; tell them apart by
	// whether the name itself resolves.
	if len(results) == 0 && notFound {
		if _, err := resolver.LookupHost(ctx, args.Host); err != nil {
			if ctx.Err() != nil {
				return "", fmt.Errorf("DNS query timed out after %ds", args.Timeout)
			}
			var de *net.DNSError
			if !errors.As(err, &de) || !de.IsNotFound {
				return "", err
			}
			return "", fmt.Errorf("%s: no such host", args.Host)
		}
	}

	if ctx.Err() != nil {
		return "", fmt.Errorf("DNS query timed out after %ds", args.Timeout)
	}
	if len(results) == 0 && lookupErr != nil {
		return "", lookupErr
	}
	response := NslookupResponse{
		Host:    args.Host,
		Records: results,
	}

	out, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to encode response: %v", err)
	}

	return string(out), nil
}
