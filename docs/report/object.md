# Object Report

## A-03 — Core types

- `Hash` is a fixed `[32]byte` SHA-256 array: always a valid digest, usable as a map key, and ordered like its hex form.
- `Snapshot` is a hash map from path to blob hash: average O(1) lookup and insert, O(n) memory.
- Go map iteration order is random, so anything printed or stored goes through `Paths`, which sorts byte-wise in O(n log n).
- `Tree` lists the entries of one directory; sorting them by name gives equal directories equal hashes (a Merkle tree).
- A `Commit` keeps only the hashes of its parents, so history is a DAG that can be walked in O(V + E).
- Shared errors live in one place, so every command prints the same messages; only `cli` turns them into exit codes.
