<p align="center">
  <img src="assets/nexum-logo.svg" alt="Nexum logo" width="180">
</p>

# Nexum

> A lightweight, Git-inspired version control system built as a data structures project.

Nexum explores how version control works under the hood: how file snapshots are stored, how commits form a history graph, and how branches and merges can be represented and managed.

The goal is to build a small, understandable version control engine that demonstrates the core ideas behind tools such as Git—not to reproduce the complete Git command set or guarantee Git repository compatibility.

## Project goals

- Model file contents and directory snapshots using content-addressed objects.
- Represent commits and their parent relationships as a directed acyclic graph (DAG).
- Track the current revision, branches, and staged changes.
- Implement common version-control workflows through a command-line interface.
- Explore graph traversal, hashing, tree structures, and merge algorithms in a practical project.

## Core concepts

| Concept | Role in Nexum |
| --- | --- |
| **Blob** | Stores the contents of a file. |
| **Tree** | Represents a directory snapshot and points to its entries. |
| **Commit** | Records a snapshot, metadata, and parent commit reference(s). |
| **Object store** | Persists objects and identifies them by their content hash. |
| **Index** | Keeps track of changes prepared for the next commit. |
| **HEAD** | Identifies the current branch or revision. |
| **References** | Give readable names to commits, such as branch names. |

## Planned capabilities

The project specification covers the following areas. These are planned capabilities; their implementation status will be updated as development progresses.

- **Repository initialization** — create the internal metadata and object-storage structure.
- **Staging and commits** — track selected changes and create snapshots.
- **Status and history** — inspect working-tree changes and traverse commit history.
- **Branches and checkout** — create and switch between lines of development.
- **Merge** — combine histories and detect conflicts, including three-way merge scenarios.
- **Stash** — temporarily save and restore uncommitted changes.
- **Rebase** — replay commits onto a different base.
- **Bisect** — narrow down the commit that introduced a problem by searching history.

See [ROADMAP.md](ROADMAP.md) for the development outline.

## Design focus

Nexum is intended to make the underlying data structures and algorithms visible and understandable:

- Content-addressed object storage
- Trees and recursive directory traversal
- Commit graphs and DAG traversal
- Reference and index management
- Ancestor discovery and merge-base calculation
- Three-way merge and conflict detection
- History search and bisect strategies

## Project status

**Status: Initial setup / development in progress.**

The repository documentation is being established. Implementation details, supported commands, build instructions, and verified examples will be added as the codebase takes shape.

## Building and running

Build and run instructions will be added once the implementation language, build system, and executable interface are in place.

## Scope

Nexum is an educational, Git-inspired project. It is not intended to be a drop-in replacement for Git, and compatibility with Git repositories or Git's full command-line interface is not currently a project goal.

## Contributing

Issues, suggestions, and discussions are welcome. If you want to contribute, please describe the proposed change and its motivation before making major design changes.

## License

No license has been specified yet. Until one is added, all rights remain with the copyright holder; do not assume the code is available for reuse, modification, or redistribution.
