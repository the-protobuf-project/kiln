package render

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// expand returns line as it is printed, and for every byte offset in line
// (and one past its end) the terminal column at which that byte is drawn.
//
// Spans count bytes, so the column table is what turns a span into the
// place to draw its underline. Tabs become spaces up to the next tab stop,
// so the underline lines up whatever the terminal's own tab width is. A
// trailing carriage return is dropped. Other control characters and invalid
// UTF-8 are printed as U+FFFD, so source text cannot send escape sequences
// to the terminal.
func expand(line string, tab int) (string, []int) {
	var b strings.Builder
	cols := make([]int, len(line)+1)
	col := 0
	for i := 0; i < len(line); {
		r, size := utf8.DecodeRuneInString(line[i:])
		for j := i; j < i+size; j++ {
			cols[j] = col
		}
		i += size
		switch {
		case r == '\t':
			n := tab - col%tab
			b.WriteString(strings.Repeat(" ", n))
			col += n
		case r == '\r' && i == len(line):
			// The end of a CRLF line.
		case unicode.IsControl(r) || (r == utf8.RuneError && size == 1):
			b.WriteRune(utf8.RuneError)
			col++
		default:
			b.WriteRune(r)
			col += runeWidth(r)
		}
	}
	cols[len(line)] = col
	return b.String(), cols
}

// runeWidth returns how many terminal columns r takes: 0 for combining
// marks and format characters, 2 for East Asian wide characters and emoji,
// and 1 otherwise. It is an approximation; the standard library has no
// width tables.
func runeWidth(r rune) int {
	switch {
	case r < 0x300:
		return 1
	case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		return 0
	case wide(r):
		return 2
	}
	return 1
}

// wideRanges are the inclusive ranges of code points drawn two columns
// wide: Hangul Jamo, CJK, Yi, Hangul syllables, fullwidth forms and emoji.
var wideRanges = [...][2]rune{
	{0x1100, 0x115F}, {0x2E80, 0x303E}, {0x3041, 0x4DBF}, {0x4E00, 0xA4CF},
	{0xAC00, 0xD7A3}, {0xF900, 0xFAFF}, {0xFE30, 0xFE4F}, {0xFF00, 0xFF60},
	{0xFFE0, 0xFFE6}, {0x1F300, 0x1F64F}, {0x1F900, 0x1F9FF}, {0x20000, 0x3FFFD},
}

// wide reports whether r is in wideRanges.
func wide(r rune) bool {
	for _, w := range wideRanges {
		if r >= w[0] && r <= w[1] {
			return true
		}
	}
	return false
}
