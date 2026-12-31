# Repo Report

## A-10 — Repository layer

- `repo` is the single way into a repository: it ties together the object store, index, refs and working files.
- Commits and trees never change, so each is read once and kept in a hash map, O(1) on later use.
- `Flatten` walks a tree with a stack in O(n); `BuildTree` sorts the paths and builds folders bottom up, storing identical folders once.
- `LocalChanges` compares HEAD, the index and the working files in O(W + I + k log k), hashing only files whose size or time cannot rule out a change.
- `Init` builds `.minigit` in a temporary folder and renames it, so a failed `init` leaves nothing behind.
- `Stats` counts disk reads, so tests prove that unchanged files and shared folders are not read again.
