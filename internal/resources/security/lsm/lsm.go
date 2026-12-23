// Package lsm reports Linux security modules from the worker's filesystem.
package lsm

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
)

type status struct {
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}

type profile struct {
	Name string `json:"name"`
	Mode string `json:"mode"`
}

type appArmor struct {
	status
	ProfilesStatus    status    `json:"profiles_status"`
	Profiles          []profile `json:"profiles,omitempty"`
	ProfilesTruncated bool      `json:"profiles_truncated,omitempty"`
}

const modulesPath = "sys/kernel/security/lsm"
const appArmorParam = "sys/module/apparmor/parameters/enabled"
const appArmorProfiles = "sys/kernel/security/apparmor/profiles"
const selinuxEnforce = "sys/fs/selinux/enforce"

func Read(_ []byte) (string, error) {
	data, err := json.Marshal(read(os.DirFS("/")))
	return string(data), err
}

func read(files fs.FS) map[string]any {
	moduleStatus := status{State: "available"}
	active := []string{}
	modules, err := fs.ReadFile(files, modulesPath)
	if err != nil {
		moduleStatus = failed(err)
	} else {
		for item := range strings.SplitSeq(strings.TrimSpace(string(modules)), ",") {
			if label := strings.TrimSpace(item); label != "" {
				active = append(active, label)
			}
		}
	}
	app := appArmor{status: status{State: "unknown"}, ProfilesStatus: status{State: "unavailable"}}
	if moduleStatus.State == "available" {
		if slices.Contains(active, "apparmor") {
			app.State = "enabled"
		} else {
			app.State = "disabled"
		}
	}
	if flag, err := fs.ReadFile(files, appArmorParam); err == nil {
		switch strings.TrimSpace(string(flag)) {
		case "Y":
			app.State = "enabled"
		case "N":
			app.State = "disabled"
		}
	} else if app.State == "unknown" && errors.Is(err, fs.ErrPermission) {
		app.status = failed(err)
	}
	if app.State != "disabled" {
		if profiles, err := files.Open(appArmorProfiles); err == nil {
			app.State = "enabled"
			app.ProfilesStatus.State = "available"
			scanner := bufio.NewScanner(profiles)
			totalBytes := 0
			for scanner.Scan() {
				line := scanner.Text()
				split := strings.LastIndex(line, " (")
				if split < 0 || !strings.HasSuffix(line, ")") {
					continue
				}
				totalBytes += len(line)
				if len(app.Profiles) == 4096 || totalBytes > 256<<10 {
					app.ProfilesTruncated = true
					break
				}
				app.Profiles = append(app.Profiles, profile{Name: line[:split], Mode: line[split+2 : len(line)-1]})
			}
			if err := scanner.Err(); err != nil {
				app.ProfilesStatus = failed(err)
			}
			profiles.Close()
		} else {
			app.ProfilesStatus = failed(err)
		}
	} else {
		app.ProfilesStatus.State = "inactive"
	}
	se := status{State: "unknown"}
	if mode, err := fs.ReadFile(files, selinuxEnforce); err == nil {
		switch strings.TrimSpace(string(mode)) {
		case "1":
			se.State = "enforcing"
		case "0":
			se.State = "permissive"
		default:
			se.Detail = "unrecognized SELinux mode"
		}
	} else if moduleStatus.State == "available" && !slices.Contains(active, "selinux") {
		se.State = "disabled"
	} else {
		se = failed(err)
	}
	return map[string]any{"scope": "worker filesystem", "modules": active, "modules_status": moduleStatus, "apparmor": app, "selinux": se}
}

func failed(err error) status {
	if errors.Is(err, fs.ErrPermission) {
		return status{State: "denied", Detail: err.Error()}
	}
	return status{State: "unavailable", Detail: err.Error()}
}
