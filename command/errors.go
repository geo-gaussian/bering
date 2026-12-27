package command

import (
	"errors"
	"fmt"
)

// ExitError carries a process exit code alongside a cause.
type ExitError struct {
	Code int
	Err  error
}

// Error returns the wrapped error message, or a generic status when Err is nil.
func (e *ExitError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("exit status %d", e.Code)
}

// Unwrap returns the wrapped error for errors.Is/errors.As.
func (e *ExitError) Unwrap() error {
	return e.Err
}

// ExitCode returns a positive process exit code.
func (e *ExitError) ExitCode() int {
	if e.Code <= 0 {
		return 1
	}
	return e.Code
}

// NewExitError wraps err with an explicit process exit code.
func NewExitError(code int, err error) error {
	return &ExitError{Code: code, Err: err}
}

// ExitCode returns the process exit code for an error: zero for nil, an
// ExitCode() implementation when present, otherwise one.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var coder interface{ ExitCode() int }
	if errors.As(err, &coder) {
		return coder.ExitCode()
	}
	return 1
}
