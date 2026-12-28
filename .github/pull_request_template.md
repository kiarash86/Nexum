<!-- PR title uses the commit format: type(scope): summary (we squash and merge).
     Keep the PR focused on one task, about 400 changed lines or fewer. -->

## What changed

## Why

## Task

Task ID:
Closes #

## Tests

<!-- Which normal, edge and error cases did you add or run? -->

## Report snippet

<!-- What did you add to docs/report/<module>.md: data structure, reason, cost? -->

## Definition of done

- [ ] Follows the command specification and core algorithms in the project plan
- [ ] Tests cover normal, edge and error cases (atomic commands also compare `StateDigest`)
- [ ] CI is green (`gofmt`, `go vet`, tests, coverage)
- [ ] `docs/commands.md` or `docs/decisions.md` is up to date
- [ ] At least 5 report lines added under `docs/report/`
- [ ] The related issue is linked above
- [ ] Contract changes only: `contract` label added and all three members approve
- [ ] Approved by the next member in the review cycle (A → B, B → C, C → A)
