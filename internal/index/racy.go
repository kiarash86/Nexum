package index

// Unchanged reports whether a working file with this size and modification
// time still has the content staged for path, so it need not be read. A file
// modified no earlier than the index was written may have changed again
// within the same tick of the clock (the "racy" case), so it is not trusted.
func (x *Index) Unchanged(path string, size, modTime int64) bool {
	e, ok := x.Get(path)
	return ok && e.Size == size && e.ModTime == modTime && modTime < x.written
}
