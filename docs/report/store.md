# Store Report

## A-06 — Object store

- The store is content-addressed: the key of an object is the SHA-256 of its bytes, so it works like a persistent hash map.
- Blobs, trees and commits have separate folders; identical content is written once, so files unchanged between commits cost nothing.
- `Put` and `Get` are O(n) in the object size because of hashing; finding the file is a single file-system lookup.
- Writes go to a temporary file in the same folder that is then renamed, so a failed write never leaves a partial object.
- `Get` rehashes what it reads, so a damaged file is reported instead of being used.
- Resolving a prefix reads the names in `commits/`, O(c log c) for c commits, and needs at least 4 characters.
