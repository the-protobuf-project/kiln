package graphql

import (
	"fmt"
	"unicode/utf8"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// kind is what a token is.
type kind uint8

const (
	end   kind = iota // the end of the file, or of what can be read
	punct             // one of ! $ & ( ) ... : = @ [ ] { | }
	word              // a name
	whole             // an integer
	real              // a number with a fraction or an exponent
	text              // a string, with its escapes resolved
	block             // a block string, with its indentation taken away
)

// token is one token of a file. Its place is from start to end, in bytes.
type token struct {
	kind       kind
	text       string
	start, end int
}

// bom is the byte order mark, which the spec ignores like white space.
const bom = "\xef\xbb\xbf"

// lexer reads the tokens of a file, as the October 2021 edition of the
// GraphQL spec says. After an error, which it reports, it gives only the end.
type lexer struct {
	file   *source.File
	src    []byte
	pos    int
	rep    *report
	failed bool
}

// span returns the place from a to b in the file.
func (l *lexer) span(a, b int) source.Span {
	return source.Span{File: l.file.Path, Start: l.file.Pos(a), End: l.file.Pos(b)}
}

// fail reports a syntax error from a to b. Nothing is read after it.
func (l *lexer) fail(a, b int, format string, args ...any) token {
	if !l.failed {
		l.rep.Errorf(CodeSyntax, l.span(a, min(b, len(l.src))), format, args...)
	}
	l.failed, l.pos = true, len(l.src)
	return token{kind: end, start: len(l.src), end: len(l.src)}
}

// next returns the next token, after what the spec ignores: white space, line
// ends, commas, comments, and the byte order mark.
func (l *lexer) next() token {
	if l.failed {
		return token{kind: end, start: len(l.src), end: len(l.src)}
	}
	l.skip()
	start := l.pos
	if start == len(l.src) {
		return token{kind: end, start: start, end: start}
	}
	switch c := l.src[start]; {
	case c == '.':
		if !l.has("...") {
			return l.fail(start, start+1, "a dot must be one of three, as in ...")
		}
		l.pos += 3
		return token{kind: punct, text: "...", start: start, end: l.pos}
	case isPunct(c):
		l.pos++
		return token{kind: punct, text: string(c), start: start, end: l.pos}
	case nameStart(c):
		for l.pos < len(l.src) && (nameStart(l.src[l.pos]) || digit(l.src[l.pos])) {
			l.pos++
		}
		return token{kind: word, text: string(l.src[start:l.pos]), start: start, end: l.pos}
	case c == '-' || digit(c):
		return l.number()
	case c == '"':
		if l.has(`"""`) {
			return l.blockString()
		}
		return l.string()
	}
	r, size := utf8.DecodeRune(l.src[start:])
	return l.fail(start, start+size, "%s cannot be here", describeRune(r))
}

// skip moves past what the spec ignores.
func (l *lexer) skip() {
	for l.pos < len(l.src) {
		switch c := l.src[l.pos]; {
		case c == ' ' || c == '\t' || c == ',' || c == '\n' || c == '\r':
			l.pos++
		case c == '#':
			// A comment ends at its line, or before a control character,
			// which the spec allows nowhere and next reports.
			for l.pos < len(l.src) && (l.src[l.pos] >= 0x20 || l.src[l.pos] == '\t') {
				l.pos++
			}
		case l.has(bom):
			l.pos += len(bom)
		default:
			return
		}
	}
}

// has reports whether the text at the place being read starts with s.
func (l *lexer) has(s string) bool {
	return len(l.src)-l.pos >= len(s) && string(l.src[l.pos:l.pos+len(s)]) == s
}

// number reads an integer or a float. What follows must not continue it: 1.5.2,
// 0x1 and 12ab are errors, and so is 01.
func (l *lexer) number() token {
	start := l.pos
	if l.src[l.pos] == '-' {
		l.pos++
	}
	if l.pos < len(l.src) && l.src[l.pos] == '0' {
		if l.pos++; l.pos < len(l.src) && digit(l.src[l.pos]) {
			return l.fail(start, l.pos+1, "a number cannot start with 0 and go on")
		}
	} else if !l.digits() {
		return l.fail(start, l.pos+1, "a number needs a digit here")
	}
	k := whole
	if l.pos < len(l.src) && l.src[l.pos] == '.' {
		k, l.pos = real, l.pos+1
		if !l.digits() {
			return l.fail(start, l.pos+1, "a number needs a digit after its point")
		}
	}
	if l.pos < len(l.src) && (l.src[l.pos] == 'e' || l.src[l.pos] == 'E') {
		k, l.pos = real, l.pos+1
		if l.pos < len(l.src) && (l.src[l.pos] == '+' || l.src[l.pos] == '-') {
			l.pos++
		}
		if !l.digits() {
			return l.fail(start, l.pos+1, "a number needs a digit in its exponent")
		}
	}
	if l.pos < len(l.src) && (l.src[l.pos] == '.' || nameStart(l.src[l.pos]) || digit(l.src[l.pos])) {
		return l.fail(start, l.pos+1, "a number cannot go on like this")
	}
	return token{kind: k, text: string(l.src[start:l.pos]), start: start, end: l.pos}
}

// digits moves past digits, and reports whether there was one.
func (l *lexer) digits() bool {
	at := l.pos
	for l.pos < len(l.src) && digit(l.src[l.pos]) {
		l.pos++
	}
	return l.pos > at
}

func isPunct(c byte) bool {
	switch c {
	case '!', '$', '&', '(', ')', ':', '=', '@', '[', ']', '{', '|', '}':
		return true
	}
	return false
}

func nameStart(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func digit(c byte) bool     { return c >= '0' && c <= '9' }

// describeRune names a character in a message, so that one that cannot be
// seen can still be told.
func describeRune(r rune) string {
	if r < 0x20 || r == 0x7f || r == utf8.RuneError {
		return fmt.Sprintf("the character U+%04X", r)
	}
	return fmt.Sprintf("the character %q", r)
}
