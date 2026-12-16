package source

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestPos checks the column conversion against the rule protoc and
// protocompile compute columns by, at every character of some hard lines.
func TestPos(t *testing.T) {
	lines := []string{
		"plain ascii",
		"\tone tab",
		"\t\ttwo tabs\tand one inside",
		"1234567\tjust before a stop, 12345678\tjust after",
		"héllo → wörld 日本語 🙂 end",
		"\té\t→\t🙂\tmixed",
		"bad utf-8 \xff\xfe then text",
		"",
	}
	f := NewFile("x.proto", []byte(strings.Join(lines, "\n")))
	s := NewColumns(f)
	offset := 0
	for ln, line := range lines {
		col := 0
		for i := 0; i <= len(line); i++ {
			if i == len(line) || utf8.RuneStart(line[i]) {
				got, ok := s.pos(ln, col)
				want := Pos{Line: ln + 1, Col: i + 1, Offset: offset + i}
				if !ok || got != want {
					t.Errorf("line %d column %d: got %+v %v, want %+v", ln, col, got, ok, want)
				}
			}
			switch {
			case i == len(line):
			case line[i] == '\t':
				col += 8 - col%8
			case utf8.RuneStart(line[i]):
				col++
			}
		}
		if _, ok := s.pos(ln, col+1); ok {
			t.Errorf("line %d: a column past the end converts", ln)
		}
		offset += len(line) + 1
	}
	if _, ok := s.pos(len(lines), 0); ok {
		t.Error("a line past the end converts")
	}
	if _, ok := s.pos(-1, 0); ok {
		t.Error("a negative line converts")
	}
}

func TestWhole(t *testing.T) {
	f := NewFile("x", []byte("a;\n  b;  \nc; d;\ne;"))
	for text, want := range map[string]string{"a;": "a;\n", "b;": "  b;  \n", "c;": "c;", "e;": "e;"} {
		at := strings.Index(string(f.Content), text)
		s := f.Whole(Span{File: "x", Start: f.Pos(at), End: f.Pos(at + len(text))})
		if got := f.Text(s); got != want {
			t.Errorf("%q widens to %q, want %q", text, got, want)
		}
	}
	if got := f.Indent(2); got != "  " {
		t.Errorf("indent is %q", got)
	}
}
