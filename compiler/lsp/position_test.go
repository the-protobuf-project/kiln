package lsp

import (
	"path/filepath"
	"testing"
)

func TestPositions(t *testing.T) {
	// A tab is one character. 书 is three bytes and one UTF-16 unit, 🙂 four
	// bytes and two units.
	text := "a\tb\r\n书名 🙂x\ry\n\xffz"
	for _, tc := range []struct {
		offset int
		utf16  Position
		utf8   Position
	}{
		{0, Position{0, 0}, Position{0, 0}},
		{2, Position{0, 2}, Position{0, 2}},
		{3, Position{0, 3}, Position{0, 3}},         // before the CR
		{4, Position{0, 3}, Position{0, 3}},         // inside the line break
		{5, Position{1, 0}, Position{1, 0}},         // 书
		{8, Position{1, 1}, Position{1, 3}},         // 名
		{12, Position{1, 3}, Position{1, 7}},        // 🙂
		{14, Position{1, 3}, Position{1, 7}},        // inside 🙂
		{16, Position{1, 5}, Position{1, 11}},       // x
		{18, Position{2, 0}, Position{2, 0}},        // y after a lone CR
		{20, Position{3, 0}, Position{3, 0}},        // a byte that is not UTF-8
		{21, Position{3, 1}, Position{3, 1}},        // z
		{len(text), Position{3, 2}, Position{3, 2}}, // the end
	} {
		for _, utf8 := range []bool{false, true} {
			want := tc.utf16
			if utf8 {
				want = tc.utf8
			}
			l := newLines([]byte(text), utf8)
			if got := l.position(tc.offset); got != want {
				t.Errorf("utf8 %v: offset %d is %+v, want %+v", utf8, tc.offset, got, want)
			}
		}
	}
	l := newLines([]byte(text), false)
	for p, want := range map[Position]int{
		{1, 3}: 12, {1, 4}: 12, {1, 5}: 16, // the middle of 🙂 is its start
		{0, 99}: 3, {9, 0}: len(text), // past the end of a line, and of the text
	} {
		if got := l.offset(p); got != want {
			t.Errorf("%+v is offset %d, want %d", p, got, want)
		}
	}
}

func TestUTF8Encoding(t *testing.T) {
	text := "syntax = \"proto3\";\npackage acme.v1;\n// 书 🙂\nmessage M { /* 书🙂 */ Nope n = 1; }\n"
	dir := workspace(t, map[string]string{"acme/v1/m.proto": text})
	path := filepath.Join(dir, "acme/v1/m.proto")
	for _, tc := range []struct {
		offered  []string
		encoding string
		start    uint32
	}{
		{nil, "utf-16", 22},
		{[]string{"utf-32", "utf-16"}, "utf-16", 22},
		{[]string{"utf-8", "utf-16"}, "utf-8", 26},
	} {
		c := start(t, Options{})
		got := c.initialize(dir, map[string]any{"general": map[string]any{"positionEncodings": tc.offered}})
		if enc := got["capabilities"].(map[string]any)["positionEncoding"]; enc != tc.encoding {
			t.Errorf("%v: %v", tc.offered, enc)
		}
		c.open(path, text, 1)
		p := c.diagnostics(fileURI(path), 1)
		if errorsIn(p) == 0 || p.Diagnostics[0].Range.Start != (Position{3, tc.start}) {
			t.Errorf("%v: %+v", tc.offered, p.Diagnostics)
		}
		c.stop()
	}
}
