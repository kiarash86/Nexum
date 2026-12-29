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
| 2026-12-25 | store.Get checks the content against the hash in the file name | A damaged object is reported, never used |
| 2026-12-25 | ResolveCommitPrefix itself applies the 4-character minimum | The rule lives in one place |
| 2026-12-25 | The store has New and Init besides the contract operations | repo.Init needs the object folders |
| 2026-12-28 | graph.CommitSource has one method, Commit(Hash) (object.Commit, error); unknown hash wraps object.ErrNotFound | Smallest possible contract, easy to fake; matches repo.Commit |
| 2026-12-28 | Graph fixtures are drawn from text lines ("m 180 x y") and hashes come from the names | A history is readable in the test, and hashes are the same on every run |
| 2026-12-28 | testkit may import object (graph fixtures only); it still never imports graph | FakeSource satisfies graph.CommitSource by shape alone, so no cycle |
| 2026-12-28 | graph.Between(src, exclude []Hash, include Hash): several excluded commits, one included; two BFS sides share one parent cache | Serves rev-list, rebase and bisect (many goods); each commit is read at most once |
| 2026-12-28 | Ancestors returns a slice in BFS order, not a set | The BFS queue is already the answer; callers build a set if they need one |
| 2026-12-28 | Report PDF: pandoc to HTML, then headless Chrome (docs/report/sample/build.sh); wkhtmltopdf is rejected | wkhtmltopdf overlapped and clipped Persian text on the sample page | main
