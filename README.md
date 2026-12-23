<p align="center">
  <img src="assets/nexum-logo.svg" alt="Nexum logo" width="180">
</p>

<h1 align="center">Nexum</h1>

<p align="center">
  A small, Git-inspired version control engine built with Go.
</p>

<p align="center">
  <em>Explore the data structures and algorithms behind version control.</em>
</p>

---

## Overview

Nexum is an educational command-line version control system designed to explore the ideas behind tools such as Git. It models file snapshots, content-addressed storage, commit history, branches, and merge operations through a deliberately small and understandable implementation.

The project is being developed as a data structures and algorithms mini-project. Its focus is not to recreate all of Git, but to implement a defined set of version-control workflows while making the underlying data structures and algorithms explicit.

> **Project status:** Initial repository setup. The architecture and feature set are planned; implementation and verified usage instructions are still in progress. The commands and capabilities below describe the target specification, not necessarily working functionality in the current repository.

## Goals

- Build a command-line version control tool in **Go 1.23+**.
- Store file contents and directory snapshots as content-addressed objects.
- Represent commit history as a directed acyclic graph (DAG).
- Implement staging, commits, branches, history navigation, and merge workflows.
- Apply and test graph algorithms, hashing, tree structures, heaps, stacks, and dynamic programming in a practical system.
- Keep the implementation deterministic, modular, and testable.

## Planned command set

The target interface is a command named `minigit`.

| Area | Commands | Purpose |
| --- | --- | --- |
| Repository | `init` | Initialize a repository. |
| Working tree | `add`, `status`, `diff` | Stage changes and inspect tracked, staged, and unstaged changes. |
| History | `commit`, `log` | Create snapshots and inspect commit history. |
| Branching | `branch`, `checkout` | Create/list branches and switch to a branch or revision. |
| Integration | `merge` | Combine histories using three-way merge. |
| Commit replay | `cherry-pick`, `revert`, `rebase` | Replay or reverse changes across history. |
| Temporary changes | `stash` | Save, list, restore, or drop a work-in-progress snapshot. |
| History search | `bisect` | Narrow down the commit that introduced a problem. |

Some commands have additional modes:

- `log --order=date` and `log --order=topo` control history ordering; `log -- <path>` filters history by path.
- `merge --squash` applies a merge result without creating a merge commit.
- `stash list`, `stash pop`, and `stash drop [n]` manage saved work.
- `bisect start`, `bisect good`, `bisect bad`, and `bisect reset` manage a bisect session.

### Planned bonus features

- Line-level diff using the **Longest Common Subsequence (LCS)** algorithm.
- `rev-list A..B` for listing commits reachable from one revision but not the other.
- `shortlog` for grouping commits.
- `log --graph [--all]` for a graphical view of commit history.

## Core model

Nexum uses a small set of version-control primitives:

| Component | Responsibility |
| --- | --- |
| **Blob** | Stores the raw bytes of a file. |
| **Tree** | Represents a directory and references its entries. |
| **Commit** | Records a snapshot, metadata, and zero, one, or two parent commits. |
| **Object store** | Stores objects by their SHA-256 content hash and avoids duplicate objects. |
| **Index** | Tracks the paths and file versions staged for the next commit. |
| **References** | Maps branch names to commits. |
| **HEAD** | Identifies the current branch or a detached revision. |

Repository metadata is stored in a `.minigit/` directory inside the working directory. The planned object store separates blobs, trees, and commits by type.

## Architecture

The codebase is organized into small Go packages with explicit dependency boundaries:

```text
cmd/minigit/       Application entry point
internal/
├── object/        Object types, hashing, encoding
├── store/         Persistent object storage
├── index/         Staging index
├── refs/          Branch references and HEAD
├── worktree/      Working-directory operations
├── repo/          Repository access and snapshots
├── graph/         Commit graph algorithms
├── diff/          Tree and line-level differences
├── merge/         Three-way merge engine
├── ops/           Version-control command operations
├── cli/           Argument parsing and command output
└── testkit/       Test helpers and fixtures
e2e/               End-to-end scenarios and golden test data
docs/              Design notes and project report
```

The architecture separates disk access from the algorithmic core:

- `object` defines data types and serialization.
- `store`, `index`, `refs`, and `worktree` handle persistence and filesystem operations.
- `repo` acts as the gateway to repository state.
- `graph`, `diff`, and `merge` contain focused algorithmic logic and are designed to be testable independently of disk I/O.
- `ops` coordinates repository operations; `cli` handles user input and output.

## Design principles

**Content-addressed storage.** Objects are identified by SHA-256 hashes. Identical file contents are stored once, and directory trees are represented using a Merkle-tree structure.

**Two representations of snapshots.** Trees are stored hierarchically on disk, while operations use a flat path-to-hash snapshot in memory. This keeps storage efficient while simplifying operations such as merge and rebase.

**A shared three-way merge engine.** Merge, cherry-pick, revert, rebase, and stash restoration are designed to reuse one `ThreeWay` implementation rather than duplicate conflict logic.

**Plan, Verify, Apply.** Destructive operations first calculate their result, then verify conflicts and safety conditions, and only then apply changes. References are updated last so a failed operation does not leave a partially updated repository.

**Deterministic behavior.** Paths and serialized entries are sorted consistently. Time and author information can be controlled through the environment, making tests repeatable.

**Testable boundaries.** The CLI is designed around `Run(args, env)`, allowing command behavior to be tested without changing the process working directory or relying on global state.

## Algorithms and data structures

The project puts particular emphasis on:

- **Hash maps** for indexes and in-memory snapshots.
- **Merkle trees** for content-addressed directory snapshots.
- **DAG traversal** with BFS and visited sets for ancestor discovery.
- **Merge-base calculation** using ancestor-set intersection.
- **Binary heaps** for topological commit ordering.
- **Stacks** for LIFO stash behavior.
- **Three-way merge** for combining snapshots and detecting conflicts.
- **Dynamic programming (LCS)** for the optional line-level diff.
- **Graph-based search** for bisecting commit history.

## Technology

- **Language:** Go 1.23 or later
- **Dependencies:** Go standard library only
- **Interface:** Command-line application
- **Storage:** Local filesystem under `.minigit/`
- **Testing:** Go unit tests, command-level integration tests, and end-to-end golden scenarios

## Development

See [ROADMAP.md](ROADMAP.md) for the planned implementation stages.

The project plan also defines a collaborative workflow:

- Feature branches follow `feat/<task-id>-<slug>`; fixes, tests, and documentation use `fix/`, `test/`, and `docs/` prefixes.
- Commit messages follow `type(scope): summary`, for example `feat(merge): detect merge conflicts`.
- Changes are intended to be reviewed through focused pull requests and tested before integration.

### Build and test

Build and test commands will be finalized alongside the Go module and build setup. Once the implementation is in place, the standard Go toolchain is expected to be used, including:

```bash
go test ./...
go build ./cmd/minigit
```

These commands are included as the intended Go workflow; they are not yet verified against an implemented codebase.

## Scope and limitations

Nexum is intentionally smaller than Git. The current project specification does **not** include:

- Remote repositories or `push` / `pull`.
- Compatibility with Git's on-disk repository format.
- Interactive rebase (`rebase -i`).
- Garbage collection or branch deletion.
- Git ignore rules, executable-bit tracking, or line-ending conversion.
- A full replacement for Git's command-line interface.

## License

No license has been selected yet. Until a license is added, all rights remain with the copyright holder.
