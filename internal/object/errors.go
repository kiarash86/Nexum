package object

import (
	"errors"
	"slices"
	"strings"
)

// There are three kinds of errors. A *UserError exits with code 1, a
// *UsageError with code 2, and any other error is an internal one, printed
// with the prefix "internal error: ". Only cli turns them into exit codes and
// adds the leading "Error: ".

// Causes that callers test with errors.Is.
var (
	ErrNotFound  = errors.New("not found")
	ErrAmbiguous = errors.New("ambiguous")
)

// UserError is a problem the user can fix.
type UserError struct {
	Msg string
	Err error // the cause, if any
}

func (e *UserError) Error() string { return e.Msg }

// Unwrap lets errors.Is see the cause.
func (e *UserError) Unwrap() error { return e.Err }

// UsageError is a malformed command line.
type UsageError struct {
	Msg string
}

func (e *UsageError) Error() string { return e.Msg }

// ErrNotRepository reports that the current directory has no .minigit.
var ErrNotRepository error = &UserError{
	Msg: "not a minigit repository (run 'minigit init' in the project root)",
}

// UnknownRevision reports a revision that names nothing.
func UnknownRevision(rev string) error {
	return &UserError{Msg: "unknown revision '" + rev + "'", Err: ErrNotFound}
}

// AmbiguousRevision reports a hash prefix that matches several commits.
func AmbiguousRevision(rev string) error {
	return &UserError{Msg: "ambiguous revision '" + rev + "'", Err: ErrAmbiguous}
}

// UncommittedChanges refuses a command because tracked files have changes.
func UncommittedChanges(paths []string) error {
	return &UserError{Msg: "uncommitted changes in tracked files:" + pathList(paths)}
}

// UntrackedOverwritten refuses a command that would overwrite untracked files.
func UntrackedOverwritten(command string, paths []string) error {
	return &UserError{Msg: "untracked files would be overwritten by " + command + ":" + pathList(paths)}
}

// Conflict reports the paths that command could not merge.
func Conflict(command string, paths []string) error {
	ending := "Operation aborted. No changes were made."
	if command == "merge" {
		ending = "Merge aborted. No changes were made."
	}
	return &UserError{Msg: command + " conflict in the following files:" + pathList(paths) + "\n" + ending}
}

// pathList puts each path on its own line, sorted, leaving the input as it is.
func pathList(paths []string) string {
	var b strings.Builder
	for _, p := range slices.Sorted(slices.Values(paths)) {
		b.WriteString("\n  - " + p)
	}
	return b.String()
}
