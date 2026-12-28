# Object Report

## A-03 — Core types

- `Hash` is a fixed `[32]byte` SHA-256 array: always a valid digest, usable as a map key, and ordered like its hex form.
- `Snapshot` is a hash map from path to blob hash: average O(1) lookup and insert, O(n) memory.
- Go map iteration order is random, so anything printed or stored goes through `Paths`, which sorts byte-wise in O(n log n).
- `Tree` lists the entries of one directory; sorting them by name gives equal directories equal hashes (a Merkle tree).
- A `Commit` keeps only the hashes of its parents, so history is a DAG that can be walked in O(V + E).
- Shared errors live in one place, so every command prints the same messages; only `cli` turns them into exit codes.

## A-05 — Serialization

- A tree is stored as one `<kind> <hash> <name>` line per entry, sorted by name byte-wise in O(k log k).
- A commit is stored as `tree`, `parent`, `author` and `time` lines, an empty line, then the message.
- The order is fixed, so equal content always gives the same bytes and the same hash, which deduplication relies on.
- Decoding re-encodes and compares, so a corrupt or hand-edited object is reported instead of misread, at O(n) extra cost.
- Golden tests fix the bytes and SHA-256 values (computed with `sha256sum`), so a format change cannot go unnoticed.
