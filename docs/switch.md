# SwitchTo and ResetTo (task B-02)

Status: **proposal, waiting for approval by C** (C-05, C-10..C-14 call these functions).
Source in the plan: section 5.4. Owner: B.

## In one picture

```text
HEAD snapshot (from)        target snapshot (to)
  a.txt  h1                   a.txt  h1      same        -> not touched
  b.txt  h2                   b.txt  h9      different   -> rewritten
  c.txt  h3                   (absent)       different   -> deleted
  (absent)                    d.txt  h4      different   -> created
```


`P` (the affected paths) = `{b.txt, c.txt, d.txt}`. Only these paths are checked,
written or removed. `a.txt`, and any local change to it, is never looked at.

## Signatures

```go
// Pure. No disk. Sorted result.
func Affected(from, to object.Snapshot) []string

// Checkout, switch to a commit, bisect step.
func SwitchTo(r *repo.Repo, from, to object.Snapshot, force bool, command string) error

// Stash. Index and working tree become exactly `snapshot`.
func ResetTo(r *repo.Repo, snapshot object.Snapshot) error
```

The caller writes HEAD or the branch ref **after** these return (4.7.2, step 3).

## SwitchTo: three stages

### 1. Plan (memory only)

`P = Affected(from, to)`. A missing path counts as a value ("absent"), so a new file
(`absent -> h`) and a deleted file (`h -> absent`) are both differences.

### 2. Verify (reads, never writes)

For each `p` in `P`, in sorted order, collect the blockers:

| Blocker | Test | `--force` |
|---|---|---|
| Local change | `Index[p] != from[p]`, or `p` is in the Index and the file differs from it on disk (changed or deleted) | ignored |
| Untracked collision | `p` is not in the Index, the file exists on disk, and `to[p]` exists | the untracked file is overwritten |
| Shape collision | a file must become a directory (or the reverse), and any existing file in the way (untracked or staged) will not be deleted by Apply | **still blocked** |
| Missing object | a blob of `to[p]` is not in the object store | still blocked |

An untracked directory is never deleted. Shape-collision detection must inspect the Index and
working tree, not only untracked files under `P`: a staged path such as `a/x` also blocks a
target file `a` when Apply will not delete `a/x`.

If the blocker list is not empty, return one error with the sorted paths and change nothing:

- local changes: `object.UncommittedChanges(paths)`
- untracked and shape collisions: `object.UntrackedOverwritten(command, paths)`

(If both kinds exist, report the local changes first. Decision for C to confirm.)

### 3. Apply (fixed order)

1. Delete files that are in `from` but not in `to` (inside `P`).
2. Remove directories that became empty.
3. Write the files of `to` that are in `P` (create directories on the way).
4. Update the Index **for paths in `P` only**, with fresh `size` and `mtime`.
5. The caller writes HEAD or the ref.

Deletes come before writes so that `a` (file) -> `a/` (directory) and back both work.

## ResetTo

`U = paths(Index) ∪ paths(HEAD snapshot) ∪ paths(snapshot)`. Before applying, keep the
shape-collision check: a tracked file that must become a directory (or the reverse) must not
be replaced when an untracked or staged file in the way will not be deleted by Apply. This
preflight check prevents the stash operation from stopping halfway through.

Apply stages 1-4 on `U` with target `snapshot`, without checking ordinary local changes:
the local changes are the very thing that was saved in the stash. At the end the Index equals
`snapshot`. A file that was only in the Index (staged add) is removed from the working tree.

## Worked examples

| Situation | Result |
|---|---|
| `b.txt` edited, target changes only `c.txt` | switch works, edit is kept |
| `b.txt` edited, target changes `b.txt` | error, lists `b.txt`; with `--force` the edit is lost |
| untracked `notes.txt`, target has no `notes.txt` | kept |
| untracked `d.txt`, target creates `d.txt` | error; with `--force` overwritten |
| untracked `a`, target has `a/b.txt` | error even with `--force` |
| `from` empty (no commit yet) | every path of `to` is "absent -> h" |

## Tests to write in B-07 (T-CHECKOUT)

- `Affected` as a table (same, changed, added, removed, empty snapshots).
- Each row of the blocker table, with and without force.
- File <-> directory in both directions.
- `StateDigest` before and after every failed call is equal.
- Local change outside `P` survives; untracked file with no collision survives.
- Order of the error list is sorted.

## Questions for C

1. Is `SwitchTo(r, from, to, force)` enough for cherry-pick, revert, rebase and stash pop, or do you need to apply a **merge result** (`to` built from `ThreeWay`)?
2. Do you agree that `ResetTo` skips Verify?
3. Which error comes first when both kinds of blockers exist?
