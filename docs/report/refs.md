# Refs Report

## A-07 — Branches and HEAD

- A branch is only a file in `refs/heads/` holding a commit hash, so creating one is O(1) and copies no history.
- `HEAD` names the current branch (`ref: refs/heads/<name>`) or, when detached, holds a commit hash.
- Before the first commit the branch file does not exist yet, while `HEAD` already names `main`.
- Names are checked before any file is touched, so a branch name can never escape `refs/heads/`.
- Refs are written to a temporary file and renamed, so a failed write never leaves a broken ref.
- Listing branches reads one directory, O(b log b) for b branches, in byte order.
