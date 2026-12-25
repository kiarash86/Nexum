package testkit

import (
	"bytes"
	"io"
	"strconv"
	"testing"

	"github.com/kiarash86/Nexum/internal/cli"
)

const (
	startTime   = 1_700_000_000 // the clock of a new Repo, in Unix seconds
	tickSeconds = 60
)

// Repo is a temporary directory that commands run in, with its own clock and
// author. It is removed when the test ends.
type Repo struct {
	Dir  string
	t    testing.TB
	vars map[string]string // the environment the commands see
}

// New returns a Repo in an empty directory, without "minigit init".
func New(t testing.TB) *Repo {
	t.Helper()
	r := &Repo{Dir: t.TempDir(), t: t, vars: map[string]string{}}
	r.SetClock(startTime)
	r.SetAuthor("tester")
	return r
}

// NewRepo is New followed by "minigit init".
func NewRepo(t testing.TB) *Repo {
	t.Helper()
	r := New(t)
	r.MustRun("init")
	return r
}

// Env returns the environment of a command that writes to stdout and stderr.
func (r *Repo) Env(stdout, stderr io.Writer) cli.Env {
	return cli.Env{
		Dir:    r.Dir,
		Stdout: stdout,
		Stderr: stderr,
		Getenv: func(key string) string { return r.vars[key] },
	}
}

// Result is what one command did.
type Result struct {
	Stdout string
	Stderr string
	Code   int
}

// Run executes a minigit command, for example r.Run("commit", "-m", "x").
func (r *Repo) Run(args ...string) Result {
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, r.Env(&stdout, &stderr))
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), Code: code}
}

// MustRun is Run for setup steps: the test stops if the command fails.
func (r *Repo) MustRun(args ...string) Result {
	r.t.Helper()
	res := r.Run(args...)
	if res.Code != 0 {
		r.t.Fatalf("minigit %q: exit code %d\n%s", args, res.Code, res.Stderr)
	}
	return res
}

// SetAuthor sets MINIGIT_AUTHOR.
func (r *Repo) SetAuthor(name string) { r.vars["MINIGIT_AUTHOR"] = name }

// SetClock sets MINIGIT_TIMESTAMP, in Unix seconds.
func (r *Repo) SetClock(unix int64) {
	r.vars["MINIGIT_TIMESTAMP"] = strconv.FormatInt(unix, 10)
}

// Tick moves the clock forward by one minute.
func (r *Repo) Tick() {
	r.t.Helper()
	now, err := strconv.ParseInt(r.vars["MINIGIT_TIMESTAMP"], 10, 64)
	if err != nil {
		r.t.Fatalf("Tick: %v", err)
	}
	r.SetClock(now + tickSeconds)
}

// CommitFile writes one file, stages it, commits it and ticks the clock, so
// every commit gets its own time.
func (r *Repo) CommitFile(name, content, msg string) {
	r.t.Helper()
	r.Write(name, content)
	r.MustRun("add", name)
	r.MustRun("commit", "-m", msg)
	r.Tick()
}
