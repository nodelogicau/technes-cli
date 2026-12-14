// Origin: nodelogicau/episodes-cli internal/apperr/apperr.go @ 93ae1917f4db
// (only the errors this tool raises)

// Package apperr defines the exit codes and the machine-readable error codes.
package apperr

import (
	"errors"
	"fmt"
)

// Exit codes, shared by the family (design D2 of bootstrap-technes-cli).
const (
	ExitOK          = 0
	ExitRuntime     = 1
	ExitUsage       = 2
	ExitNotFound    = 3
	ExitCheckFailed = 4
	ExitNoWorkspace = 5
)

// Error carries an exit code and a machine-readable error code.
type Error struct {
	Code    int
	ErrCode string
	Err     error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

func as(code int, errCode, format string, args []any) error {
	return &Error{Code: code, ErrCode: errCode, Err: fmt.Errorf(format, args...)}
}

// Usage is a caller's mistake, such as a bad flag.
func Usage(format string, args ...any) error { return as(ExitUsage, "usage", format, args) }

// Refused is a write that the profile or this tool doesn't allow.
func Refused(format string, args ...any) error { return as(ExitUsage, "refused", format, args) }

// NotFound is a skill or a version that isn't in the workspace.
func NotFound(format string, args ...any) error { return as(ExitNotFound, "not_found", format, args) }

// CheckFailed is the verdict of validate or index --check.
func CheckFailed(format string, args ...any) error {
	return as(ExitCheckFailed, "check_failed", format, args)
}

// NoWorkspace is when there is no workspace to work in.
func NoWorkspace(format string, args ...any) error {
	return as(ExitNoWorkspace, "no_workspace", format, args)
}

// NoVerdict is when validation can't say whether something is valid.
func NoVerdict(format string, args ...any) error { return as(ExitRuntime, "no_verdict", format, args) }

// Classify gives any error an exit code.
func Classify(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return &Error{Code: ExitRuntime, ErrCode: "runtime", Err: err}
}
