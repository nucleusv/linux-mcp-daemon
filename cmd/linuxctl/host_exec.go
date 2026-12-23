package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
)

func parseHostExec(words []string) (map[string]interface{}, string, error) {
	if len(words) == 0 || !filepath.IsAbs(words[0]) {
		return nil, "", fmt.Errorf("usage: linuxctl execute command <absolute-path> [--privileged true] [-- <arguments...>]")
	}
	path := words[0]
	prefix := words[1:]
	argv := []string{}
	if separator := slices.Index(prefix, "--"); separator >= 0 {
		argv = append(argv, prefix[separator+1:]...)
		prefix = prefix[:separator]
	}
	flags, extra, output := splitFlagsAndPositional(prefix)
	if len(extra) != 0 {
		return nil, "", fmt.Errorf("put executable arguments after --")
	}
	request := map[string]interface{}{"path": path, "args": argv}
	for flag, value := range flags {
		switch flag {
		case "output_format":
		case "privileged":
			on, err := strconv.ParseBool(fmt.Sprint(value))
			if err != nil {
				return nil, "", fmt.Errorf("invalid --privileged value: use true or false")
			}
			request["privileged"] = on
		default:
			return nil, "", fmt.Errorf("unknown linuxctl option --%s; put executable arguments after --", flag)
		}
	}
	return request, output, nil
}
