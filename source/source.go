// Package source describes positions and ranges in input files.
//
// Every diagnostic, fact and IR node that can be traced to text carries a
// Span, so tools can point at the exact characters a message is about and
// suggested fixes can rewrite them.
package source

import "fmt"

// Pos is a position in a file. Line and Col are 1-based and Col counts
// bytes. Offset is the 0-based byte offset. The zero Pos means unknown.
type Pos struct {
	Line   int
	Col    int
	Offset int
}

// IsValid reports whether p names a real position.
func (p Pos) IsValid() bool { return p.Line > 0 }

// Before reports whether p comes strictly before q in the same file.
func (p Pos) Before(q Pos) bool {
	if p.Line != q.Line {
		return p.Line < q.Line
	}
	return p.Col < q.Col
}

// Span is the half-open range [Start, End) in one file.
type Span struct {
	File  string
	Start Pos
	End   Pos
}

// IsValid reports whether s points into a file.
func (s Span) IsValid() bool { return s.File != "" && s.Start.IsValid() }

// String formats s as file:line:col, the form editors and terminals link.
func (s Span) String() string {
	if !s.IsValid() {
		if s.File != "" {
			return s.File
		}
		return "<unknown>"
	}
	return fmt.Sprintf("%s:%d:%d", s.File, s.Start.Line, s.Start.Col)
}

// Contains reports whether o lies entirely inside s.
func (s Span) Contains(o Span) bool {
	if s.File != o.File {
		return false
	}
	return !o.Start.Before(s.Start) && !s.End.Before(o.End)
}

// Overlaps reports whether s and o share at least one byte.
func (s Span) Overlaps(o Span) bool {
	if s.File != o.File {
		return false
	}
	return s.Start.Before(o.End) && o.Start.Before(s.End)
}
