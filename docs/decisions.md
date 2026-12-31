# Decisions

| Date | Decision | Reason |
| --- | --- | --- |
| 2026-12-23 | Package layering and "standard library only" are checked by `internal/deps_test.go` | Runs with `go test` on every OS, no extra tools |
| 2026-12-23 | `make dist` packs the submission with `git archive` | Only committed files: no `.git`, binaries or temporary files |
| 2026-12-23 | Line endings are LF on every OS (`.gitattributes`) | CRLF checkouts would fail the `gofmt` check |
| 2026-12-23 | `object.Hash` is a `[32]byte` array, not a hex string | Always a valid digest, a cheap map key, same order as hex |
| 2026-12-23 | Path lists in shared errors are sorted and printed as `  - <path>` | Same shape as the fixed merge conflict message |
| 2026-12-23 | `cli` will reach the error types through aliases in `ops` (task A-11) | `cli` may import only `ops` |
| 2026-12-23 | `Encode*` and `Decode*` signatures are published now, implemented in A-05 | Others can build against the contract |
| 2026-12-24 | `cli.Env` and a minimal `cli.Run` arrive with A-04 | `testkit` needs them; A-11 adds the parser and commands |
| 2026-12-24 | Golden files are rewritten with `go test ./internal/<package> -update` | Explicit, and limited to the package under test |
| 2026-12-24 | The commit message is stored byte for byte after the empty line, with no added newline | Decoding returns exactly what was encoded; this fixes every commit hash |
| 2026-12-24 | `DecodeTree` and `DecodeCommit` accept only the bytes their encoder writes | Detects corrupt objects; one object never has two forms |
| 2026-12-24 | Tree entry names `""`, `.` and `..` are refused too | A tree must never point outside its own directory |
| 2026-12-25 | `store.Get` checks the content against the hash in the file name | A damaged object is reported, never used |
| 2026-12-25 | `ResolveCommitPrefix` itself applies the 4-character minimum | The rule lives in one place |
| 2026-12-25 | The store has `New` and `Init` besides the contract operations | `repo.Init` needs the object folders |
| 2026-12-27 | `refs.Head` holds the branch and its commit; no branch means detached, no commit means unborn | One value covers the three states of the contract |
| 2026-12-27 | Temporary ref files start with a dot | A branch name may not, so they never show up as branches |
| 2026-12-27 | `refs.Init` creates `refs/heads` and `HEAD` | `repo.Init` needs them, like `store.Init` |
| 2026-12-27 | `worktree` refuses paths that leave the root, enter `.minigit` or pass through a symlink | No command can damage the repository or write outside it |
| 2026-12-27 | `WriteFile` replaces a symlink instead of following it | `checkout --force` must not change files outside the repository |
| 2026-12-27 | `.minigit` is matched without case | Windows and macOS file systems ignore case |
| 2026-12-29 | The index file starts with the line `minigit-index 1` | A version line lets the format change safely |
| 2026-12-29 | `index.Load` accepts only the bytes that `Save` writes | A damaged index is reported, never half read |
| 2026-12-29 | The racy rule is `Index.Unchanged` | `status` and `LocalChanges` share one implementation |
| 2026-12-30 | `repo.Init` builds `.minigit` in a temporary folder and renames it | A failed init leaves nothing behind |
| 2026-12-30 | `repo` also offers `Tree`, `WriteBlob`, `ReadBlob`, `LoadIndex`, `SaveIndex` and `Head` | `ops` may not import the storage packages |
| 2026-12-30 | A tracked file replaced by a symlink or folder counts as deleted | The working files listing holds only regular files |
