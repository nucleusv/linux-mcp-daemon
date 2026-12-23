package lsm

import (
	"testing"
	"testing/fstest"
)

func TestReportsVisibleLSMState(t *testing.T) {
	files := fstest.MapFS{
		modulesPath:      &fstest.MapFile{Data: []byte("capability,apparmor,selinux\n")},
		appArmorProfiles: &fstest.MapFile{Data: []byte("profile with spaces (enforce)\nsecond (complain)\n")},
		selinuxEnforce:   &fstest.MapFile{Data: []byte("0")},
	}
	got := read(files)
	app := got["apparmor"].(appArmor)
	se := got["selinux"].(status)
	if app.State != "enabled" || app.ProfilesStatus.State != "available" || len(app.Profiles) != 2 || app.Profiles[0].Name != "profile with spaces" || app.Profiles[1].Mode != "complain" || se.State != "permissive" {
		t.Fatalf("%v", got)
	}
	delete(files, modulesPath)
	delete(files, selinuxEnforce)
	if found := read(files)["selinux"].(status).State; found != "unavailable" {
		t.Fatal(found)
	}
	files[modulesPath] = &fstest.MapFile{Data: []byte("capability\n")}
	if found := read(files)["selinux"].(status).State; found != "disabled" {
		t.Fatal(found)
	}
}
