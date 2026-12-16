package source

import "testing"

func TestFilePositions(t *testing.T) {
	f := NewFile("a.proto", []byte("ab\ncd\n"))
	if got := f.Pos(3); got.Line != 2 || got.Col != 1 {
		t.Fatalf("Pos(3) = %+v", got)
	}
	if got := f.Line(2); got != "cd" {
		t.Fatalf("Line(2) = %q", got)
	}
	s := Span{File: "a.proto", Start: f.At(2, 1), End: f.At(2, 3)}
	if got := f.Text(s); got != "cd" {
		t.Fatalf("Text = %q", got)
	}
	if s.String() != "a.proto:2:1" {
		t.Fatalf("String = %q", s.String())
	}
}
