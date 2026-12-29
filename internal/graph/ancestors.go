package graph

import "github.com/kiarash86/Nexum/internal/object"

///////////////////////////////////////////////////////////////////////////////

// side is one BFS front: a queue with its own head pointer and visited set.
// Nothing is removed from queue, so at the end it lists every visited commit.
type side struct {
	queue []object.Hash
	head  int
	seen  map[object.Hash]bool
}

///////////////////////////////////////////////////////////////////////////////

func newSide(tips ...object.Hash) *side {
	var s *side
	var h object.Hash

	s = &side{seen: map[object.Hash]bool{}}
	for _, h = range tips {
		s.push(h)
	}
	return s
}

///////////////////////////////////////////////////////////////////////////////

// push marks h when it joins the queue, so it never joins twice.
func (s *side) push(h object.Hash) {
	if s.seen[h] {
		return
	}
	s.seen[h] = true
	s.queue = append(s.queue, h)
}

///////////////////////////////////////////////////////////////////////////////

func (s *side) isEmpty() bool {
	return s.head == len(s.queue)
}

///////////////////////////////////////////////////////////////////////////////

// pop returns the next commit and moves the head pointer. Check isEmpty first.
func (s *side) pop() object.Hash {
	s.head++
	return s.queue[s.head-1]
}

///////////////////////////////////////////////////////////////////////////////

// reader remembers the parents of every commit it has read, so two sides that
// meet do not ask the source for the same commit again.
type reader struct {
	src     CommitSource
	parents map[object.Hash][]object.Hash
}

///////////////////////////////////////////////////////////////////////////////

func newReader(src CommitSource) *reader {
	return &reader{src: src, parents: map[object.Hash][]object.Hash{}}
}

///////////////////////////////////////////////////////////////////////////////

// step moves one side forward by one commit and returns that commit.
func (r *reader) step(s *side) (object.Hash, error) {
	var h, p object.Hash
	var list []object.Hash
	var c object.Commit
	var ok bool
	var err error

	h = s.pop()
	list, ok = r.parents[h]
	if !ok {
		c, err = r.src.Commit(h)
		if err != nil {
			return h, err
		}
		list = c.Parents
		r.parents[h] = list
	}
	for _, p = range list {
		s.push(p)
	}
	return h, nil
}

///////////////////////////////////////////////////////////////////////////////

// walkBoth moves the two sides in turns, one commit each, until both are done.
func (r *reader) walkBoth(red, blue *side) error {
	var err error

	for !red.isEmpty() || !blue.isEmpty() {
		if !red.isEmpty() {
			_, err = r.step(red)
			if err != nil {
				return err
			}
		}
		if !blue.isEmpty() {
			_, err = r.step(blue)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

///////////////////////////////////////////////////////////////////////////////

// Ancestors returns h and every commit reachable from it, in BFS order.
// Time and memory: O(V + E).
func Ancestors(src CommitSource, h object.Hash) ([]object.Hash, error) {
	var r *reader
	var s *side
	var err error

	r = newReader(src)
	s = newSide(h)
	for !s.isEmpty() {
		_, err = r.step(s)
		if err != nil {
			return nil, err
		}
	}
	return s.queue, nil
}

///////////////////////////////////////////////////////////////////////////////

// IsAncestor reports whether a is reachable from b. A commit is an ancestor
// of itself. The walk stops as soon as it meets a. Worst case O(V + E).
func IsAncestor(src CommitSource, a, b object.Hash) (bool, error) {
	var r *reader
	var s *side
	var h object.Hash
	var err error

	r = newReader(src)
	s = newSide(b)
	for !s.isEmpty() {
		h, err = r.step(s)
		if err != nil {
			return false, err
		}
		if h == a {
			return true, nil
		}
	}
	return false, nil
}

///////////////////////////////////////////////////////////////////////////////

// Between returns the ancestors of include that are not ancestors of any
// commit in exclude, in BFS order. It serves rev-list A..B, the range of
// rebase and the candidates of bisect (one bad, many goods).
//
// Two sides walk in turns, one commit each: red from the excluded tips, blue
// from include. What both reach is common history and is dropped at the end.
// Do not stop where they first meet: a longer red path may still arrive at a
// commit that blue already holds. Time and memory: O(V + E).
func Between(src CommitSource, exclude []object.Hash, include object.Hash) ([]object.Hash, error) {
	var r *reader
	var red, blue *side
	var out []object.Hash
	var h object.Hash
	var err error

	r = newReader(src)
	red = newSide(exclude...)
	blue = newSide(include)
	err = r.walkBoth(red, blue)
	if err != nil {
		return nil, err
	}
	for _, h = range blue.queue {
		if !red.seen[h] {
			out = append(out, h)
		}
	}
	return out, nil
}
