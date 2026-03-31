// Package errs provides error wrapping and structured error helpers.
package errs

import "fmt"

// Op represents an operation name for error context.
type Op string

// Wrap wraps an error with operation context.
func Wrap(op Op, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}
