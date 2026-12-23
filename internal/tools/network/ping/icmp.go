package ping

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/netpolicy"
)

func ICMPPing(argsJSON []byte) (string, error) {
	var args struct {
		Host          string            `json:"host"`
		Count         int               `json:"count"`
		Timeout       int               `json:"timeout"`
		NetworkPolicy *netpolicy.Policy `json:"_network_policy"`
	}
	if err := json.Unmarshal(argsJSON, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	host := strings.TrimSpace(args.Host)
	if host == "" {
		return "", fmt.Errorf("host argument is required")
	}
	if args.Count == 0 {
		args.Count = 3
	}
	if args.Count < 1 || args.Count > 5 {
		return "", fmt.Errorf("count must be from 1 to 5")
	}
	if args.Timeout == 0 {
		args.Timeout = 5
	}
	if args.Timeout < 1 || args.Timeout > 20 {
		return "", fmt.Errorf("timeout must be from 1 to 20 seconds")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(args.Timeout+1)*time.Second)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", host, err)
	}
	var target string
	var blocked error
	for _, addr := range addresses {
		if err := args.NetworkPolicy.Check(host, addr.IP); err != nil {
			blocked = err
			continue
		}
		target = addr.String()
		break
	}
	if target == "" {
		if blocked != nil {
			return "", blocked
		}
		return "", fmt.Errorf("no addresses found for %s", host)
	}

	// Give ping the checked IP so it cannot resolve the hostname again.
	cmd := exec.CommandContext(ctx, "ping", "-n", "-c", strconv.Itoa(args.Count), "-w", strconv.Itoa(args.Timeout), target)
	output, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case ctx.Err() != nil:
		return "", fmt.Errorf("ICMP check of %s: %w", target, ctx.Err())
	case errors.Is(err, exec.ErrNotFound):
		return "", fmt.Errorf("ping is not installed on the machine running the worker")
	case errors.As(err, &exitErr) && exitErr.ExitCode() == 1:
		// Linux ping returns 1 when the requested replies do not arrive.
	default:
		return "", fmt.Errorf("ping %s: %w: %s", target, err, strings.TrimSpace(string(output)))
	}

	result, err := json.Marshal(map[string]interface{}{
		"host": host, "address": target, "success": err == nil, "output": strings.TrimSpace(string(output)),
	})
	return string(result), err
}
