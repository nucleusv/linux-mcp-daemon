//go:build linux

package main

import (
	"os"
	"strings"

	"github.com/nucleusv/linux-mcp-daemon/internal/logging"
	"github.com/nucleusv/linux-mcp-daemon/internal/tools/lvm"
	"github.com/nucleusv/linux-mcp-daemon/internal/worker"
)

func probeLVM(name string) string {
	local := lvm.Availability(name, os.Stat)
	if !worker.Containerized {
		return local
	}
	hint := "Local worker: " + local + " Host worker: "
	distinct, err := worker.IsContainerized()
	if err != nil || !distinct {
		return hint + "availability unknown."
	}
	root, err := os.OpenRoot("/proc/1/root")
	if err != nil {
		return hint + "availability unknown."
	}
	defer root.Close()
	return hint + lvm.Availability(name, func(p string) (os.FileInfo, error) { return root.Stat(strings.TrimPrefix(p, "/")) })
}

func logLVMStatus() {
	logging.Info("LVM2 executable availability", "pvs", probeLVM("pvs"), "vgs", probeLVM("vgs"), "lvs", probeLVM("lvs"))
}
