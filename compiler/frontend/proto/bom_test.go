package proto

import "testing"

// TestByteOrderMark checks the spans of a file that starts with a byte order
// mark, which protocompile skips before it counts offsets.
func TestByteOrderMark(t *testing.T) {
	for _, head := range []string{"syntax = \"proto3\";", "edition = \"2024\";"} {
		text := "\xef\xbb\xbf" + head + "\r\npackage a;\r\nmessage C {\r\n\t/* \U0001F600 */ Nope n = 1;\r\n}\r\n"
		_, diags, _ := runNext(t, map[string]string{"c.proto": text})
		if len(diags) == 0 {
			t.Fatalf("%s: no problem found", head)
		}
		s := diags[0].Span
		if got := text[s.Start.Offset:s.End.Offset]; got != "Nope" || s.Start.Line != 4 || s.Start.Col != 13 {
			t.Errorf("%s: the span %v is %q", head, s, got)
		}
	}
}
