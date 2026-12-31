# Replay driver (C-02)

`Replay` runs `ThreeWay`. On conflict it returns an error and writes nothing.

## Proposed signatures (to be agreed with A)

- `Replay(command string, base, ours, theirs object.Snapshot) (object.Snapshot, error)`
  - The conflict error is built with `object.Conflict(command, paths)`.
- `NewCommit(r, snap, parents, message) (object.Hash, error)`
  - Builds the tree with `BuildTree`; reads author and time from the environment.
  - Does not move any branch or HEAD.

## Inputs per command

| Command | base | ours | theirs | Commit parents | Message |
|---|---|---|---|---|---|
| merge | merge base | HEAD | other branch | HEAD, other | `Merge <other> into <current>` |
| merge --squash | merge base | HEAD | other branch | no commit | - |
| cherry-pick C | parent of C | HEAD | C | HEAD | message of C |
| revert C | C | HEAD | parent of C | HEAD | `Revert <message of C>` |
| rebase (each c) | parent of c | last replayed commit | c | last replayed commit | message of c |
| stash pop | stash base | HEAD | stash snapshot | no commit | - |

## Rules

- The parent of a root commit is an empty snapshot.
- Order: plan, verify, apply; the branch or HEAD is written last.
- cherry-pick and revert create no commit if the result equals HEAD.
- rebase skips unchanged commits and stops completely on the first conflict.
- stash pop keeps the entry on the stack if there is a conflict.
