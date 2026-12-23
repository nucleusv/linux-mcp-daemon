// Package reboot reports the distribution's reboot marker in the worker filesystem.
package reboot

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
)

const marker = "run/reboot-required"
const provider = "usr/share/update-notifier/notify-reboot-required"

type state struct {
	State    string   `json:"state"`
	Scope    string   `json:"scope"`
	Source   string   `json:"source,omitempty"`
	Packages []string `json:"packages"`
	Note     string   `json:"note,omitempty"`
}

func Read(_ []byte) (string, error) {
	data, err := json.Marshal(probe(os.DirFS("/")))
	return string(data), err
}

func probe(files fs.FS) state {
	result := state{State: "unknown", Scope: "worker filesystem", Packages: []string{}}
	if _, err := fs.Stat(files, marker); err == nil {
		result.State, result.Source = "required", "/"+marker
		data, err := fs.ReadFile(files, marker+".pkgs")
		if err == nil {
			for _, pkg := range strings.Fields(string(data)) {
				if !slices.Contains(result.Packages, pkg) {
					result.Packages = append(result.Packages, pkg)
				}
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			result.Note = "Could not read the package list: " + err.Error()
		}
		return result
	} else if !errors.Is(err, fs.ErrNotExist) {
		result.Source, result.Note = "/"+marker, err.Error()
		return result
	}
	if _, err := fs.Stat(files, provider); err == nil {
		result.State, result.Source = "clear", "/"+provider
		result.Note = "The reboot marker is absent."
	} else {
		result.Note = "No supported reboot marker provider is visible."
	}
	return result
}
