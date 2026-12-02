package picoshare

import (
	"fmt"
	"strconv"
)

// ParseBehindProxy interprets the value of the PS_BEHIND_PROXY environment
// variable. An empty value means PicoShare is not behind a proxy. Otherwise,
// the value must be a boolean such as "true", "false", "1", or "0".
func ParseBehindProxy(value string) (bool, error) {
	if value == "" {
		return false, nil
	}
	behind, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("PS_BEHIND_PROXY must be a boolean, got %q: %w", value, err)
	}
	return behind, nil
}
