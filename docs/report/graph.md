# Graph Report

## B-01 — Commit source and graph fixtures

- Graph algorithms read commits only through `graph.CommitSource`, an interface with one method. The real repository and a test double both implement it, so the algorithms stay pure (no disk).
- The test double, `FakeSource`, counts how often each hash is asked for. "Each commit is visited at most once" becomes a test: after a traversal `MostCalls()` must be 1.
- Fixtures are drawn as text lines `name time parents...`. A parent must be drawn before its child, so every drawing is a DAG by construction. Cost to build: linear in the number of lines.
- Hashes are derived from the commit names, so tests are reproducible and failure messages can print `Y` instead of 64 hex digits.
- Fixtures: `Linear`, `Diamond`, `CrissCross`, `SkewedClock`, `EqualTimestamps`, `ExampleP17`, `NearTrap`.
- `NearTrap` shows why stopping at the first BFS hit is wrong: X is reached before Y, yet Y is the merge base.

## B-04 — Ancestors, IsAncestor, Between

- Each BFS front (`side`) is a queue with a head pointer and a visited set. The queue is never shortened, so at the end it lists the visited commits.
- `Between` moves two fronts in turns: one from the excluded tips, one from `include`. The answer is what only the second one reached.
- The fronts cannot stop where they first meet: a longer path from the excluded side may still reach a commit the other side already holds (`NearTrap`).
- A true bidirectional BFS is not possible here, because a commit knows its parents but not its children. Both fronts walk towards the roots.
- Parents are cached, so each commit is read at most once per call.
- `IsAncestor(a, b)` walks from `b` and stops when it meets `a`.
- Cost of each: O(V + E) time and memory in the worst case.
- Tests: the fixtures, unknown commits, one read per commit, early stop, late meeting, and 200 random DAGs (fixed seed) compared with a recursive depth-first search.

## B-05 — MergeBases

- Red walks from `a`, blue from `b`, with the same `walkBoth` that `Between` uses. A commit with both colours is a common ancestor.
- A common ancestor that is a parent of another common one is not nearest, so it is marked. The unmarked ones are the merge bases, sorted by hash.
- Marking parents is enough: every commit on the way from one common ancestor to an older one is common too.
- Two results mean a criss-cross history; no result means unrelated histories.
- Cost: O(V + E) for the walks and O(k log k) to sort k bases.
- Tests: spec p.17, criss-cross, the BFS trap, unrelated histories, unknown commits, and 300 random DAGs compared with a brute-force answer.
