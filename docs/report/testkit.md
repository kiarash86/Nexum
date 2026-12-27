# Testkit Report

## A-04 — Test helpers

- Each test runs in its own temporary directory with a fixed clock and author, so output and hashes are reproducible without sleeping.
- Commands go through the same `cli.Run` as the program, and tests read stdout, stderr and the exit code.
- `StateDigest` is a SHA-256 over every directory and file, names and contents, except `objects/`; equal digests before and after a failed command show it was atomic. Cost: linear in the total file size.
- The name and length of each file are hashed before its content, so two different sets of files never feed the hash the same bytes.
- `CountObjects` counts object files, to prove that duplicate content creates no new blob.
- `Golden` compares output with `testdata/*.golden` and rewrites it with `-update`.
