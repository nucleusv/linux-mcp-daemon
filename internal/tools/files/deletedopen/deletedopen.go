// Package deletedopen reports unlinked regular files held by visible processes.
package deletedopen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

type row struct {
	PID    int    `json:"pid"`
	FD     int    `json:"fd"`
	Path   string `json:"path"`
	Device uint64 `json:"device"`
	Inode  uint64 `json:"inode"`
	Size   int64  `json:"size_bytes"`
}

type report struct {
	Files     []row `json:"files"`
	Partial   bool  `json:"partial"`
	Truncated bool  `json:"truncated"`
}

func List(raw []byte) (string, error) {
	args := struct {
		Mount string `json:"mount"`
		Limit int    `json:"limit"`
	}{Limit: 50}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if !filepath.IsAbs(args.Mount) || args.Limit < 1 || args.Limit > 1000 {
		return "", fmt.Errorf("mount must be an absolute path and limit must be from 1 to 1000")
	}
	var mount syscall.Stat_t
	if err := syscall.Stat(args.Mount, &mount); err != nil {
		return "", err
	}
	processes, err := os.ReadDir("/proc")
	if err != nil {
		return "", err
	}
	result := report{Files: []row{}}
	for _, process := range processes {
		pid, err := strconv.Atoi(process.Name())
		if err != nil || pid <= 0 {
			continue
		}
		dir := filepath.Join("/proc", process.Name(), "fd")
		descriptors, err := os.ReadDir(dir)
		if err != nil {
			if !os.IsNotExist(err) {
				result.Partial = true
			}
			continue
		}
		for _, descriptor := range descriptors {
			fd, err := strconv.Atoi(descriptor.Name())
			if err != nil {
				continue
			}
			path := filepath.Join(dir, descriptor.Name())
			var info syscall.Stat_t
			if err := syscall.Stat(path, &info); err != nil {
				if !os.IsNotExist(err) {
					result.Partial = true
				}
				continue
			}
			if info.Dev != mount.Dev || info.Nlink != 0 || info.Mode&syscall.S_IFMT != syscall.S_IFREG {
				continue
			}
			target, err := os.Readlink(path)
			if err != nil {
				if !os.IsNotExist(err) {
					result.Partial = true
				}
				continue
			}
			// A process can close and reuse a descriptor while it is being inspected.
			var current syscall.Stat_t
			if err := syscall.Stat(path, &current); err != nil || current.Ino != info.Ino || current.Dev != info.Dev {
				result.Partial = true
				continue
			}
			if len(result.Files) == args.Limit {
				result.Truncated = true
				break
			}
			result.Files = append(result.Files, row{PID: pid, FD: fd, Path: target, Device: uint64(info.Dev), Inode: uint64(info.Ino), Size: info.Size})
		}
		if result.Truncated {
			break
		}
	}
	out, err := json.Marshal(result)
	return string(out), err
}
