package graphql

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// string reads a string in quotes, which ends on its line.
func (l *lexer) string() token {
	start := l.pos
	l.pos++
	var out strings.Builder
	for {
		if l.pos >= len(l.src) || l.src[l.pos] == '\n' || l.src[l.pos] == '\r' {
			return l.fail(start, l.pos, "this string has no end on its line; a string over several lines needs three quotes")
		}
		switch c := l.src[l.pos]; {
		case c < 0x20 && c != '\t':
			return l.fail(l.pos, l.pos+1, "%s cannot be in a string; write it as an escape", describeRune(rune(c)))
		case c == '"':
			l.pos++
			return token{kind: text, text: out.String(), start: start, end: l.pos}
		case c == '\\':
			r, ok := l.escape()
			if !ok {
				return token{kind: end, start: len(l.src), end: len(l.src)}
			}
			out.WriteRune(r)
		default:
			_, size := utf8.DecodeRune(l.src[l.pos:])
			out.Write(l.src[l.pos : l.pos+size])
			l.pos += size
		}
	}
}

// escapes holds what a backslash and a character stand for, other than \u.
var escapes = map[byte]rune{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}

// escape reads one escape, and two for a pair of surrogates. It reports
// whether it was one.
func (l *lexer) escape() (rune, bool) {
	start := l.pos
	if l.pos+1 < len(l.src) {
		if r, ok := escapes[l.src[l.pos+1]]; ok {
			l.pos += 2
			return r, true
		}
	}
	if !l.has("\\u") {
		l.fail(start, start+2, "this is no escape that GraphQL knows")
		return 0, false
	}
	r, ok := l.unicode()
	if ok && r >= 0xd800 && r <= 0xdbff && l.has("\\u") {
		if low, ok := l.unicode(); ok && low >= 0xdc00 && low <= 0xdfff {
			return (r-0xd800)<<10 + (low - 0xdc00) + 0x10000, true
		}
	}
	if ok && (r < 0 || r >= 0xd800 && r <= 0xdfff || r > utf8.MaxRune) {
		l.fail(start, l.pos, "this escape is no Unicode scalar value")
		return 0, false
	}
	if !ok {
		e := start + 2
		for e < len(l.src) && e < start+12 && strings.IndexByte("0123456789abcdefABCDEF{}", l.src[e]) >= 0 {
			e++
		}
		l.fail(start, e, "\\u needs four hexadecimal digits, or some in braces")
	}
	return r, ok
}

// unicode reads \uXXXX or \u{X...} and returns the number it gives.
func (l *lexer) unicode() (rune, bool) {
	l.pos += 2
	digits, braced := 4, l.pos < len(l.src) && l.src[l.pos] == '{'
	if braced {
		l.pos++
		digits = strings.IndexByte(string(l.src[l.pos:min(len(l.src), l.pos+9)]), '}')
	}
	if digits <= 0 || l.pos+digits > len(l.src) {
		return 0, false
	}
	n, err := strconv.ParseUint(string(l.src[l.pos:l.pos+digits]), 16, 32)
	if err != nil {
		return 0, false
	}
	l.pos += digits
	if braced {
		l.pos++
	}
	return rune(n), true
}

// blockString reads a string in three quotes. Only \""" is an escape in it.
func (l *lexer) blockString() token {
	start := l.pos
	l.pos += 3
	var raw strings.Builder
	for {
		switch {
		case l.pos >= len(l.src):
			return l.fail(start, start+3, "this block string has no end")
		case l.has(`\"""`):
			raw.WriteString(`"""`)
			l.pos += 4
		case l.has(`"""`):
			l.pos += 3
			return token{kind: block, text: blockValue(raw.String()), start: start, end: l.pos}
		case l.src[l.pos] < 0x20 && l.src[l.pos] != '\t' && l.src[l.pos] != '\n' && l.src[l.pos] != '\r':
			return l.fail(l.pos, l.pos+1, "%s cannot be in a block string", describeRune(rune(l.src[l.pos])))
		default:
			raw.WriteByte(l.src[l.pos])
			l.pos++
		}
	}
}

// blockValue returns what a block string says, as the spec's BlockStringValue
// does: the indentation that all lines after the first have in common is
// taken away, and so are blank lines at the start and the end.
func blockValue(raw string) string {
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n"), "\n")
	common := -1
	for _, line := range lines[1:] {
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if indent < len(line) && (common < 0 || indent < common) {
			common = indent
		}
	}
	for i := 1; common > 0 && i < len(lines); i++ {
		lines[i] = lines[i][min(common, len(lines[i])):]
	}
	for len(lines) > 0 && strings.Trim(lines[0], " \t") == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.Trim(lines[len(lines)-1], " \t") == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}
