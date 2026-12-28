# Graph Report

## B-01 — Commit source and graph fixtures

- Graph algorithms read commits only through `graph.CommitSource`, an interface with one method. The real repository and a test double both implement it, so the algorithms stay pure (no disk).
- The test double, `FakeSource`, counts how often each hash is asked for. "Each commit is visited at most once" becomes a test: after a traversal `MostCalls()` must be 1.
- Fixtures are drawn as text lines `name time parents...`. A parent must be drawn before its child, so every drawing is a DAG by construction. Cost to build: linear in the number of lines.
- Hashes are derived from the commit names, so tests are reproducible and failure messages can print `Y` instead of 64 hex digits.
- Fixtures: `Linear`, `Diamond`, `CrissCross`, `SkewedClock`, `EqualTimestamps`, `ExampleP17`, `NearTrap`.
- `NearTrap` shows why stopping at the first BFS hit is wrong: X is reached before Y, yet Y is the merge base.
