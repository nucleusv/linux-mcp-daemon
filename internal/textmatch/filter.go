package textmatch

import (
	"fmt"
	"regexp"
	"strings"
)

const RegexDescription = "Match a line or log message using Go regexp (RE2) syntax, up to 4096 bytes. Example: (?i)timeout|connection refused. Lookaround and backreferences are unsupported. Use either regex or contains."

// Compile prepares a literal or a RE2 filter. An absent filter matches every line.
func Compile(contains, regex *string, fold bool) (func(string) bool, error) {
	if regex != nil {
		if contains != nil {
			return nil, fmt.Errorf("specify either contains or regex, not both")
		}
		pattern := *regex
		if len(pattern) == 0 || len(pattern) > 4096 {
			return nil, fmt.Errorf("regex must contain 1 to 4096 bytes")
		}
		if fold {
			pattern = "(?i)" + pattern
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid regex: %w", err)
		}
		return re.MatchString, nil
	}
	needle := ""
	if contains != nil {
		needle = *contains
	}
	if fold {
		needle = strings.ToLower(needle)
		return func(line string) bool { return strings.Contains(strings.ToLower(line), needle) }, nil
	}
	return func(line string) bool { return strings.Contains(line, needle) }, nil
}
