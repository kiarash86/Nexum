# Index Report

## A-09 — Staging area

- The index is a slice of entries sorted by path and searched with binary search: O(log n) to find, O(n) to insert; files added in path order append in amortized O(1).
- In byte order the contents of a folder form one contiguous range, so removing a folder is a binary search and one cut.
- It never holds both `a` and `a/b`: `Set` removes the file or folder that is in the way.
- Size and modification time let `status` skip unchanged files; a file modified no earlier than the index was written is read again (the racy rule).
- `Save` writes a temporary file and renames it, and `Load` accepts only the exact saved form.
