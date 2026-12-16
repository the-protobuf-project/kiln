package source

import "unicode/utf8"

// tabWidth is the distance between tab stops in source code info.
const tabWidth = 8

// Columns converts the lines and columns of protobuf source code info to
// positions in one file.
//
// Source code info counts both from zero. A tab moves to the next multiple of
// eight and a character of several bytes is one column, which is how
// protocompile counts; protoc has a column for each byte of a character. Pos counts bytes, so a line that is not
// plain ASCII is walked from its start until the column is reached.
type Columns struct {
	file *File
	// lines says, for each line looked at so far, whether its columns are
	// bytes.
	lines []uint8
}

// NewColumns returns the Columns of f.
func NewColumns(f *File) *Columns {
	return &Columns{file: f, lines: make([]uint8, f.LineCount())}
}

// Span converts a range. It returns the zero Span when the range does not
// fit the file.
func (c *Columns) Span(startLine, startCol, endLine, endCol int) Span {
	start, ok := c.pos(startLine, startCol)
	if !ok {
		return Span{}
	}
	end, ok := c.pos(endLine, endCol)
	if !ok || end.Offset < start.Offset {
		return Span{}
	}
	return Span{File: c.file.Path, Start: start, End: end}
}

// pos converts one line and column. ok is false when the line has no such
// column.
func (c *Columns) pos(line, col int) (Pos, bool) {
	if line < 0 || col < 0 || line >= len(c.lines) {
		return Pos{}, false
	}
	data := c.file.Content
	start := c.file.lines[line]
	if c.lines[line] == 0 {
		c.lines[line] = classify(data[start:])
	}
	if c.lines[line] == plain {
		// Columns are bytes; this is nearly every line of nearly every file.
		end := len(data)
		if line+1 < len(c.lines) {
			end = c.file.lines[line+1] - 1
		}
		if col > end-start {
			return Pos{}, false
		}
		return Pos{Line: line + 1, Col: col + 1, Offset: start + col}, true
	}
	i, at := start, 0
	for ; i < len(data) && data[i] != '\n'; i++ {
		first := utf8.RuneStart(data[i])
		if at >= col && first {
			break
		}
		switch {
		case data[i] == '\t':
			at += tabWidth - at%tabWidth
		case first:
			at++
		}
	}
	if at < col {
		return Pos{}, false
	}
	return Pos{Line: line + 1, Col: i - start + 1, Offset: i}, true
}

// What is known about a line, in Columns.lines. The zero value means the
// line was not looked at yet.
const (
	plain = 1 + iota // only ASCII and no tab: a column is a byte
	mixed            // tabs or bytes outside ASCII
)

// classify returns plain or mixed for the line that starts data.
func classify(data []byte) uint8 {
	for _, b := range data {
		switch {
		case b == '\n':
			return plain
		case b == '\t' || b >= utf8.RuneSelf:
			return mixed
		}
	}
	return plain
}

// Whole returns s widened to the lines it is on, with the newline that ends
// them, when nothing else is on those lines. Deleting it leaves no empty
// line. Otherwise it returns s.
func (f *File) Whole(s Span) Span {
	a, b := s.Start.Offset, s.End.Offset
	for a > 0 && (f.Content[a-1] == ' ' || f.Content[a-1] == '\t') {
		a--
	}
	for b < len(f.Content) && (f.Content[b] == ' ' || f.Content[b] == '\t' || f.Content[b] == '\r') {
		b++
	}
	if (a > 0 && f.Content[a-1] != '\n') || (b < len(f.Content) && f.Content[b] != '\n') {
		return s
	}
	if b < len(f.Content) {
		b++
	}
	return Span{File: s.File, Start: f.Pos(a), End: f.Pos(b)}
}

// Indent returns the white space that starts line n (1-based).
func (f *File) Indent(n int) string {
	line := f.Line(n)
	for i := range len(line) {
		if line[i] != ' ' && line[i] != '\t' {
			return line[:i]
		}
	}
	return line
}
