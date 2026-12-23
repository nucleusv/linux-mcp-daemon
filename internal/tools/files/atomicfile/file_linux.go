// Package atomicfile publishes newly written Linux files without replacing existing files.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nucleusv/linux-mcp-daemon/internal/fsafe"
	"golang.org/x/sys/unix"
)

func Create(destination string, noFollow bool, write func(*os.File) error) error {
	dir, err := openDir(filepath.Dir(destination), noFollow)
	if err != nil {
		return err
	}
	defer dir.Close()
	fd, err := unix.Openat(int(dir.Fd()), ".", unix.O_TMPFILE|unix.O_WRONLY|unix.O_CLOEXEC, 0600)
	if err != nil {
		return fmt.Errorf("create unnamed file in destination directory: %w", err)
	}
	file := os.NewFile(uintptr(fd), destination)
	defer file.Close()
	if err := write(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	// Linkat fails when the destination exists, including if it was created during the write.
	if err := unix.Linkat(unix.AT_FDCWD, fmt.Sprintf("/proc/self/fd/%d", fd), int(dir.Fd()), filepath.Base(destination), unix.AT_SYMLINK_FOLLOW); err != nil {
		return fmt.Errorf("publish destination %q: %w", destination, err)
	}
	return nil
}

func openDir(dir string, noFollow bool) (*os.File, error) {
	const flags = unix.O_PATH | unix.O_DIRECTORY | unix.O_CLOEXEC
	if !noFollow {
		return os.OpenFile(dir, flags, 0)
	}
	node, err := fsafe.Open(dir)
	if err != nil {
		return nil, err
	}
	defer node.Close()
	return node.Reopen(flags)
}
