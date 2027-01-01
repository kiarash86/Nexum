// Package graph implements pure algorithms over the commit DAG.
//
// Allowed imports: object.
//
// The algorithms never open a repository. They meet commits only through a
// CommitSource (see source.go), so tests can feed them a hand-drawn history.
package graph
