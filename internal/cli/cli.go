package cli

import (
	"fmt"
	"io"
)

// Env is everything a command may use besides its arguments, so that tests
// can replace all of it.
type Env struct {
	Dir    string // the directory the command runs in
	Stdout io.Writer
	Stderr io.Writer
	Getenv func(key string) string
}

// Run executes one command line, without the program name, and returns the
// exit code: 0 for success, 1 for a user error, 2 for a usage error.
//
// Task A-11 adds the parser and the commands.
func Run(args []string, env Env) int {
	fmt.Fprintln(env.Stderr, "Error: no commands are implemented yet")
	return 2
}
