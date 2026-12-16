package build

import (
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// tabWidth is the distance between tab stops in source code info.
const tabWidth = 8

// span converts a location to a span, or to the zero span when the text
// of the file is not known or the location does not fit it.
func (s *spanner) span(loc *protoreflect.SourceLocation) source.Span {
	if s.text == nil {
		return source.Span{}
	}
	start, ok := s.pos(loc.StartLine, loc.StartColumn)
	if !ok {
		return source.Span{}
	}
	end, ok := s.pos(loc.EndLine, loc.EndColumn)
	if !ok || end.Offset < start.Offset {
		return source.Span{}
	}
	return source.Span{File: s.text.Path, Start: start, End: end}
}

// pos converts a line and column of source code info to a position.
//
// Source code info counts both from zero, and its columns are what protoc
// prints: a tab moves to the next multiple of eight and a character of
// several bytes is one column. source.Pos counts bytes, so the line is
// walked from its start until the column is reached. ok is false when the
// line has no such column.
func (s *spanner) pos(line, col int) (source.Pos, bool) {
	if line < 0 || col < 0 || line >= len(s.lines) {
		return source.Pos{}, false
	}
	data := s.text.Content
	start := s.text.At(line+1, 1).Offset
	if s.lines[line] == 0 {
		s.lines[line] = classify(data[start:])
	}
	if s.lines[line] == plain {
		// Columns are bytes; this is nearly every line of nearly every file.
		end := len(data)
		if line+1 < len(s.lines) {
			end = s.text.At(line+2, 1).Offset - 1
		}
		if col > end-start {
			return source.Pos{}, false
		}
		return source.Pos{Line: line + 1, Col: col + 1, Offset: start + col}, true
	}
	i, c := start, 0
	for ; i < len(data) && data[i] != '\n'; i++ {
		first := utf8.RuneStart(data[i])
		if c >= col && first {
			break
		}
		switch {
		case data[i] == '\t':
			c += tabWidth - c%tabWidth
		case first:
			c++
		}
	}
	if c < col {
		return source.Pos{}, false
	}
	return source.Pos{Line: line + 1, Col: i - start + 1, Offset: i}, true
}

// What is known about a line, in spanner.lines. The zero value means the
// line was not looked at yet.
const (
	plain = 1 + iota // only ASCII and no tab: a column is a byte
	mixed            // tabs or bytes outside ASCII
)

// classify returns plain or mixed for the line that starts data.
func classify(data []byte) uint8 {
	for _, c := range data {
		switch {
		case c == '\n':
			return plain
		case c == '\t' || c >= utf8.RuneSelf:
			return mixed
		}
	}
	return plain
}

// comment returns a leading comment as the IR holds it: without the one
// space that follows the comment marker on each line, and without the
// newline at the end.
func comment(c string) string {
	c = strings.TrimSuffix(c, "\n")
	if !strings.Contains(c, "\n ") {
		return strings.TrimPrefix(c, " ")
	}
	var out strings.Builder
	out.Grow(len(c))
	for c != "" {
		line, rest, more := strings.Cut(c, "\n")
		out.WriteString(strings.TrimPrefix(line, " "))
		if more {
			out.WriteByte('\n')
		}
		c = rest
	}
	return out.String()
}
