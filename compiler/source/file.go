package source

import (
	"sort"
	"sync"
)

// File is the text of one input file with a line index.
type File struct {
	// Path is the file's path as the compiler saw it, relative to an
	// import root, for example "acme/booking/v1/booking.proto".
	Path string
	// Disk is where the file was read from, or "" when it was not read
	// from disk.
	Disk string
	// Content is the file's bytes.
	Content []byte
	lines   []int // offset of the first byte of each line
}

// NewFile returns a File for path with content and builds its line index.
func NewFile(path string, content []byte) *File {
	f := &File{Path: path, Content: content, lines: []int{0}}
	for i, b := range content {
		if b == '\n' {
			f.lines = append(f.lines, i+1)
		}
	}
	return f
}

// LineCount returns the number of lines in f.
func (f *File) LineCount() int { return len(f.lines) }

// Pos converts a byte offset into a position.
func (f *File) Pos(offset int) Pos {
	line := sort.Search(len(f.lines), func(i int) bool { return f.lines[i] > offset })
	return Pos{Line: line, Col: offset - f.lines[line-1] + 1, Offset: offset}
}

// At returns the position of a 1-based line and column, with its offset
// filled in. Out-of-range values are clamped to the file.
func (f *File) At(line, col int) Pos {
	if line < 1 {
		line = 1
	}
	if line > len(f.lines) {
		line = len(f.lines)
	}
	off := f.lines[line-1] + col - 1
	if off > len(f.Content) {
		off = len(f.Content)
	}
	return Pos{Line: line, Col: col, Offset: off}
}

// Line returns line n (1-based) without its newline, or "" if out of range.
func (f *File) Line(n int) string {
	if n < 1 || n > len(f.lines) {
		return ""
	}
	end := len(f.Content)
	if n < len(f.lines) {
		end = f.lines[n] - 1
	}
	if end < f.lines[n-1] {
		return ""
	}
	return string(f.Content[f.lines[n-1]:end])
}

// Text returns the bytes s covers, or "" if s is not in f.
func (f *File) Text(s Span) string {
	a, b := s.Start.Offset, s.End.Offset
	if s.File != f.Path || a < 0 || b > len(f.Content) || a > b {
		return ""
	}
	return string(f.Content[a:b])
}

// Set is a concurrency-safe collection of files keyed by path.
type Set struct {
	mu    sync.RWMutex
	files map[string]*File
}

// NewSet returns an empty Set.
func NewSet() *Set { return &Set{files: map[string]*File{}} }

// Add stores f, replacing any file with the same path.
func (s *Set) Add(f *File) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[f.Path] = f
}

// Get returns the file at path, or nil.
func (s *Set) Get(path string) *File {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.files[path]
}

// Paths returns every stored path in sorted order.
func (s *Set) Paths() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.files))
	for p := range s.files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
