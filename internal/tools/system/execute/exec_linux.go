// Package hostexec runs approved diagnostic commands in an MCPd worker.
package hostexec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"golang.org/x/sys/unix"
)

type Request struct {
	Path       string   `json:"path"`
	Args       []string `json:"args"`
	Privileged bool     `json:"privileged,omitempty"`
}

func Parse(raw []byte) (Request, error) {
	var req Request
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return req, fmt.Errorf("invalid system/execute arguments: %w", err)
	}
	if !filepath.IsAbs(req.Path) || filepath.Clean(req.Path) != req.Path || req.Args == nil {
		return req, fmt.Errorf("system/execute requires a clean absolute path and an args array")
	}
	return req, nil
}

// CheckExecutable validates the executable path before the worker starts.
func CheckExecutable(path string) error {
	_, err := resolveExecutable(path)
	return err
}

// Packaged commands can be symlinks, as with Ubuntu's coreutils. Check every
// link and target directory before executing the resolved regular file.
func resolveExecutable(path string) (string, error) {
	for range 16 {
		if err := checkExecutableParents(filepath.Dir(path)); err != nil {
			return "", err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return "", fmt.Errorf("approved executable is unavailable: %w", err)
		}
		if info.Sys().(*syscall.Stat_t).Uid != 0 {
			return "", fmt.Errorf("approved executable must be owned by root")
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return "", fmt.Errorf("could not read approved executable link: %w", err)
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(path), target)
			}
			path = filepath.Clean(target)
			continue
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 || info.Mode().Perm()&022 != 0 || info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
			return "", fmt.Errorf("approved executable must be a protected regular executable without setuid or setgid")
		}
		if _, err := unix.Getxattr(path, "security.capability", nil); err == nil {
			return "", fmt.Errorf("approved executable must not carry file capabilities")
		} else if !errors.Is(err, unix.ENODATA) && !errors.Is(err, unix.ENOTSUP) {
			return "", fmt.Errorf("could not check executable capabilities: %w", err)
		}
		return path, nil
	}
	return "", fmt.Errorf("approved executable has too many symbolic links")
}

func checkExecutableParents(path string) error {
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return fmt.Errorf("approved executable is unavailable: %w", err)
		}
		if !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Mode().Perm()&022 != 0 {
			return fmt.Errorf("approved executable parent must be a directory owned by root and protected from writes")
		}
		if current == "/" {
			return nil
		}
	}
}

const maxOutput = 64 << 10

type boundedOutput struct {
	data      bytes.Buffer
	truncated bool
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	n := min(len(p), maxOutput-b.data.Len())
	b.data.Write(p[:n])
	b.truncated = b.truncated || n != len(p)
	return len(p), nil
}

func Run(raw []byte) (string, error) {
	req, err := Parse(raw)
	if err != nil {
		return "", err
	}
	if !config.HostExecSupported(req.Path, req.Args, os.Geteuid() == 0) {
		return "", fmt.Errorf("system/execute invocation is outside the supported diagnostics")
	}
	executable, err := resolveExecutable(req.Path)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, req.Args...)
	cmd.Args[0] = req.Path
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin:/usr/sbin", "LC_ALL=C"}
	cmd.WaitDelay = time.Second
	var stdout, stderr boundedOutput
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	status := 0
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		status = exitError.ExitCode()
	} else if err != nil {
		return "", fmt.Errorf("could not run approved executable: %w", err)
	}
	result, err := json.Marshal(map[string]any{
		"exit_code": status, "stdout": stdout.data.String(), "stderr": stderr.data.String(),
		"stdout_truncated": stdout.truncated, "stderr_truncated": stderr.truncated,
		"timed_out": ctx.Err() == context.DeadlineExceeded,
	})
	return string(result), err
}
