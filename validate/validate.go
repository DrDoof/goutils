// Package validate provides input validation helpers.
package validate

import (
	"fmt"
	"regexp"
)

var keyPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]{1,256}$`)

// Key validates a storage key string.
func Key(key string) error {
	if !keyPattern.MatchString(key) {
		return fmt.Errorf("invalid key: %q", key)
	}
	return nil
}
