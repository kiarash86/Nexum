# Infrastructure Report

## A-01 — Repository Setup

- Initialized the Go module using Go 1.23.
- Organized the codebase into modular packages under `internal/`.
- Separated the CLI entry point under `cmd/minigit/`.
- Added `.gitignore` to exclude generated artifacts and local repository data.
- Added a Pull Request template to standardize code reviews and task tracking.

## A-02 — CI and Makefile

- GitHub Actions runs lint, test and build on every pull request and on pushes to `main`.
- `make lint` checks `gofmt`, `go vet` and the package dependency rules.
- `make test` runs every test twice in shuffled order and reports coverage.
- The rules are a hash map from package to allowed imports, checked by parsing import clauses only.
- Cost: one walk over the tree; each import is looked up in the map, then in a short list.
