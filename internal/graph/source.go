package graph

import "github.com/kiarash86/Nexum/internal/object"

// CommitSource iss thethe only door through which graph code meets commits.
// repo.Repo implements it for real; testkit.FakeSource implements it for tests.
//
// The contract (locked in M0, changing it needs a PR with the "contract" label):
//
//  1. Commit returns the commit stored under h.
//  2. An unknown hash is an error that wraps object.ErrNotFound.
//     Commit never returns a zero Commit together with a nil error.
//  3. Same hash in, same commit out, every time. A commit never changes.
//  4. The caller must not modify the returned Parents slice. A source is
//     free to hand out a copy, so writing to it can never hurt the source.
//  5. Every traversal asks for each hash at most once. The Visited Set is the
//     caller's job; the source does not de-duplicate (spec p.6 and p.17).
//     Tests prove it with a counter (testkit.FakeSource.MostCalls).
//  6. A source is not safe for concurrent use. The program is single-threaded.
//
// The interface has one method on purpose: the smaller it is, the easier it
// is to fake (4.7.6, rule 9: interfaces are small and defined by the consumer).
type CommitSource interface {
	Commit(h object.Hash) (object.Commit, error)
}
