package read

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type descriptorUsage struct {
	PID   int    `json:"pid"`
	Count int    `json:"open_fd_count"`
	Soft  string `json:"nofile_soft"`
	Hard  string `json:"nofile_hard"`
}

func readDescriptorUsage(root *os.Root, pid int) (string, error) {
	limits, err := root.ReadFile("limits")
	if err != nil {
		return "", fmt.Errorf("read process limits: %w", err)
	}
	usage := descriptorUsage{PID: pid}
	for line := range strings.SplitSeq(string(limits), "\n") {
		raw, ok := strings.CutPrefix(line, "Max open files ")
		if !ok {
			continue
		}
		fields := strings.Fields(raw)
		if len(fields) >= 2 {
			usage.Soft, usage.Hard = fields[0], fields[1]
		}
		break
	}
	if usage.Soft == "" {
		return "", fmt.Errorf("process %d has no readable NOFILE limits", pid)
	}
	fds, err := root.Open("fd")
	if err != nil {
		return "", fmt.Errorf("open descriptor directory: %w", err)
	}
	defer fds.Close()
	for {
		names, err := fds.Readdirnames(256)
		usage.Count += len(names)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("count open descriptors: %w", err)
		}
	}
	data, err := json.Marshal(usage)
	return string(data), err
}
