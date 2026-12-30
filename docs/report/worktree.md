# Worktree Report

## A-08 — Working directory

- `Walk` reads every folder once with `filepath.WalkDir`, then sorts by full path, O(n log n) for n files: `a.txt` sorts before `a/b`, which folder order would get wrong.
- `.minigit`, symlinks and empty folders are never listed; names with a TAB or newline are refused because the index is TAB-separated.
- Each file carries its size and modification time, so `status` can skip unchanged files without reading them.
- `HashFile` streams the content, using constant memory whatever the file size.
- Every path must stay inside the repository, outside `.minigit`, and not pass through a symlink.
- `RemoveFile` deletes the folders it empties, walking up at most to the root, O(depth).
