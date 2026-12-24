# Decisions

| Date | Decision | Reason |
| --- | --- | --- |
| 2026-12-23 | Package layering and "standard library only" are checked by `internal/deps_test.go` | Runs with `go test` on every OS, no extra tools |
| 2026-12-23 | `make dist` packs the submission with `git archive` | Only committed files: no `.git`, binaries or temporary files |
| 2026-12-23 | Line endings are LF on every OS (`.gitattributes`) | CRLF checkouts would fail the `gofmt` check |
