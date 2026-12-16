package lsp

import (
	"bytes"
	"sort"
	"unicode/utf8"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Position is a place in a document. Both count from zero. Character counts
// UTF-16 code units, or bytes when the client and the server agreed on UTF-8.
type Position struct {
	Line      uint32 `json:"line"`
	Character uint32 `json:"character"`
}

// Range is the text from Start up to End, which is not part of it.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// lines converts between byte offsets in a text and positions of the protocol.
// It finds the lines itself, because there a lone carriage return ends one too.
type lines struct {
	text   []byte
	starts []int
	utf8   bool // characters are bytes
}

// newLines returns the lines of text.
func newLines(text []byte, utf8 bool) *lines {
	l := &lines{text: text, starts: []int{0}, utf8: utf8}
	if bytes.HasPrefix(text, []byte("\xef\xbb\xbf")) {
		l.starts[0] = 3 // an editor does not show a byte order mark
	}
	for i, b := range text {
		if b == '\n' || b == '\r' && (i+1 == len(text) || text[i+1] != '\n') {
			l.starts = append(l.starts, i+1)
		}
	}
	return l
}

// end returns the offset where line n ends, before what ends it.
func (l *lines) end(n int) int {
	end := len(l.text)
	if n+1 < len(l.starts) {
		end = l.starts[n+1] - 1
		if end > l.starts[n] && l.text[end] == '\n' && l.text[end-1] == '\r' {
			end--
		}
	}
	return end
}

// position returns the place of a byte offset. An offset inside a character is
// the start of it, and one inside a line break the end of the line.
func (l *lines) position(offset int) Position {
	n := max(sort.SearchInts(l.starts, offset+1)-1, 0)
	at, units := l.walk(n, func(i, _ int) bool { return i <= offset })
	if l.utf8 {
		units = at - l.starts[n]
	}
	return Position{uint32(n), uint32(units)}
}

// offset returns the byte offset of p. A character after the end of the line is
// the end of it, and a line after the last the end of the text.
func (l *lines) offset(p Position) int {
	if int64(p.Line) >= int64(len(l.starts)) {
		return len(l.text)
	}
	n := int(p.Line)
	at, _ := l.walk(n, func(i, units int) bool {
		if l.utf8 {
			return int64(i-l.starts[n]) <= int64(p.Character)
		}
		return int64(units) <= int64(p.Character)
	})
	return at
}

// walk goes through line n as long as fits says yes to the place after the next
// character. It returns the offset it came to and the UTF-16 code units before
// that. A byte that is not UTF-8 is one unit, as the editor shows one sign for
// it.
func (l *lines) walk(n int, fits func(offset, units int) bool) (offset, units int) {
	end := l.end(n)
	for offset = l.starts[n]; offset < end; {
		r, size := utf8.DecodeRune(l.text[offset:end])
		wide := 1
		if r > 0xffff {
			wide = 2 // a pair of surrogates
		}
		if !fits(offset+size, units+wide) {
			break
		}
		offset, units = offset+size, units+wide
	}
	return offset, units
}

// span converts a span of the text. One that is nowhere is the start of it.
func (l *lines) span(s source.Span) Range {
	if !s.IsValid() {
		return Range{}
	}
	start := l.position(s.Start.Offset)
	if !s.End.IsValid() || s.End.Offset < s.Start.Offset {
		return Range{start, start}
	}
	return Range{start, l.position(s.End.Offset)}
}
