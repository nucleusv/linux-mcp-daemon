package rpc

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/nucleusv/linux-mcp-daemon/internal/config"
)

func authorizeTransformPaths(raw json.RawMessage, allowed []string, sourceField string) (json.RawMessage, error) {
	var args map[string]json.RawMessage
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, err
	}
	for _, field := range []string{sourceField, "destination"} {
		var path string
		if err := json.Unmarshal(args[field], &path); err != nil || !filepath.IsAbs(path) {
			return nil, fmt.Errorf("%s must be an absolute path", field)
		}
		clean, ok := config.PathAllowed(path, allowed)
		if !ok {
			return nil, fmt.Errorf("elevated file operation is not authorized for %s %q", field, path)
		}
		args[field], _ = json.Marshal(clean)
	}
	if !config.CoversRoot(allowed) {
		args["_no_follow"] = json.RawMessage("true")
	}
	return json.Marshal(args)
}
