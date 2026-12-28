# Nexum Development Roadmap

This roadmap describes the intended implementation order. Items are goals, not claims that the functionality is already available.

## 1. Repository foundation

- [ ] Define the repository's internal directory layout.
- [ ] Initialize and validate a Nexum repository.
- [ ] Add consistent error handling and command-line argument parsing.
- [ ] Define object serialization and content-hash conventions.

## 2. Object storage

- [ ] Implement Blob objects for file contents.
- [ ] Implement Tree objects for directory snapshots.
- [ ] Implement Commit objects and parent references.
- [ ] Store and retrieve objects by content hash.
- [ ] Add integrity checks for stored objects.

## 3. Basic version-control workflow

- [ ] Implement the staging index.
- [ ] Add file staging.
- [ ] Create commits from the staged snapshot.
- [ ] Track HEAD and branch references.
- [ ] Implement status and commit-history inspection.

## 4. Branching and navigation

- [ ] Create and list branches.
- [ ] Switch between branches and revisions.
- [ ] Restore a working tree from a selected snapshot.
- [ ] Protect against accidentally overwriting uncommitted changes.

## 5. Merge operations

- [ ] Find common ancestors / merge bases.
- [ ] Implement three-way merge.
- [ ] Detect conflicting changes.
- [ ] Keep merge atomic: if there is any conflict, change nothing.
- [ ] Present conflicts and support their resolution.
- [ ] Create merge commits when appropriate.

## 6. Advanced history operations

- [ ] Implement stash save, list, pop, and drop workflows.
- [ ] Implement bisect-style history search.
- [ ] Implement rebase by replaying commits onto a new base.
- [ ] Add safeguards for operations that rewrite history.

## 7. Quality and documentation

- [ ] Add unit tests for object storage and serialization.
- [ ] Add tests for graph traversal and ancestor discovery.
- [ ] Add integration tests for complete command workflows.
- [ ] Document supported commands with examples.
- [ ] Add verified build and installation instructions.
- [ ] Document known limitations and design decisions.

## Completion criteria

A feature should be considered complete only when its behavior is implemented, tested, and documented. Update this checklist as work progresses.
