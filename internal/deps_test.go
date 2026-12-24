package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const modulePrefix = "github.com/kiarash86/Nexum/"


var allowedImports = map[string][]string{
	"cmd/minigit":       {"internal/cli"},
	"internal/object":   {},
	"internal/store":    {"internal/object"},
	"internal/index":    {"internal/object"},
	"internal/refs":     {"internal/object"},
	"internal/worktree": {"internal/object"},
	"internal/repo":     {"internal/object", "internal/store", "internal/index", "internal/refs", "internal/worktree"},
	"internal/graph":    {"internal/object"},
	"internal/diff":     {"internal/object"},
	"internal/merge":    {"internal/object"},
	"internal/ops":      {"internal/repo", "internal/graph", "internal/merge", "internal/diff", "internal/object"},
	"internal/cli":      {"internal/ops"},
	"internal/testkit":  {"internal/cli"},
}
