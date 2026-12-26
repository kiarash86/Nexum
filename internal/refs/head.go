package refs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// DefaultBranch is the branch that a new repository starts on.
const DefaultBranch = "main"

const refPrefix = "ref: refs/heads/"

// Head is the state of HEAD.
type Head struct {
	Branch string      // the current branch; empty when HEAD is detached
	Commit object.Hash // the commit HEAD is on; zero before the first commit
}

// Detached reports whether HEAD holds a commit instead of a branch.
func (h Head) Detached() bool { return h.Branch == "" }

// Unborn reports whether there is no commit yet.
func (h Head) Unborn() bool { return h.Commit.IsZero() }

// Init creates refs/heads and puts HEAD on DefaultBranch, which has no commit.
func (r *Refs) Init() error {
	if err := os.MkdirAll(r.headsDir(), 0o755); err != nil {
		return err
	}
	return r.WriteHead(Head{Branch: DefaultBranch})
}

// ReadHead returns the state of HEAD, with the commit of its branch.
func (r *Refs) ReadHead() (Head, error) {
	data, err := os.ReadFile(filepath.Join(r.dir, "HEAD"))
	if err != nil {
		return Head{}, err
	}
	text := strings.TrimRight(string(data), "\r\n")

	name, onBranch := strings.CutPrefix(text, refPrefix)
	if !onBranch {
		commit, err := object.ParseHash(text)
		if err != nil {
			return Head{}, fmt.Errorf("corrupt HEAD: %w", err)
		}
		return Head{Commit: commit}, nil
	}
	if !ValidBranchName(name) {
		return Head{}, fmt.Errorf("corrupt HEAD: invalid branch name %q", name)
	}
	// A branch without a file has no commit yet.
	commit, err := r.ReadBranch(name)
	if err != nil && !errors.Is(err, object.ErrNotFound) {
		return Head{}, err
	}
	return Head{Branch: name, Commit: commit}, nil
}

// WriteHead puts HEAD on h.Branch or, if h.Branch is empty, detaches it at
// h.Commit. It never moves a branch; WriteBranch does that.
func (r *Refs) WriteHead(h Head) error {
	var text string
	switch {
	case h.Detached() && h.Unborn():
		return errors.New("a detached HEAD needs a commit")
	case h.Detached():
		text = h.Commit.String()
	case !ValidBranchName(h.Branch):
		return fmt.Errorf("invalid branch name %q", h.Branch)
	default:
		text = refPrefix + h.Branch
	}
	return writeAtomic(filepath.Join(r.dir, "HEAD"), text+"\n")
}
