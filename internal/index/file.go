package index

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// header is the first line of the index file. It names the format version.
const header = "minigit-index 1\n"

// encode returns the file form: the header, then one line per entry with the
// path, hash, size and modification time separated by TABs.
func (x *Index) encode() []byte {
	var b bytes.Buffer
	b.WriteString(header)
	for _, e := range x.entries {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%d\n", e.Path, e.Hash, e.Size, e.ModTime)
	}
	return b.Bytes()
}

// Load reads an index file. A missing file is an empty index.
func Load(file string) (*Index, error) {
	f, err := os.Open(file)
	if errors.Is(err, fs.ErrNotExist) {
		return &Index{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// Time and content come from the same open file.
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	x, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("corrupt index: %w", err)
	}
	x.written = info.ModTime().UnixNano()
	return x, nil
}

func decode(data []byte) (*Index, error) {
	rest, ok := strings.CutPrefix(string(data), header)
	if !ok {
		return nil, errors.New("unknown format")
	}
	x := &Index{}
	for rest != "" {
		var line string
		line, rest, _ = strings.Cut(rest, "\n")
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			return nil, fmt.Errorf("bad line %q", line)
		}
		hash, err1 := object.ParseHash(fields[1])
		size, err2 := strconv.ParseInt(fields[2], 10, 64)
		modTime, err3 := strconv.ParseInt(fields[3], 10, 64)
		if err := errors.Join(err1, err2, err3); err != nil {
			return nil, err
		}
		if size < 0 {
			return nil, fmt.Errorf("negative size in line %q", line)
		}
		if err := x.Set(Entry{Path: fields[0], Hash: hash, Size: size, ModTime: modTime}); err != nil {
			return nil, err
		}
	}
	// Unsorted, repeated or conflicting entries would be saved differently.
	if !bytes.Equal(x.encode(), data) {
		return nil, errors.New("not in its saved form")
	}
	return x, nil
}

// Save writes the index through a temporary file, so that a failed write
// leaves the old index in place.
func (x *Index) Save(file string) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(file), ".index-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	_, err = tmp.Write(x.encode())
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}
