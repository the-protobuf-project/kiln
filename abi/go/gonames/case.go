// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CamelCase turns a protobuf name into the Go name that protoc-gen-go
// writes: "author_id" is "AuthorId", "_x" is "XX" and "foo_2bar" is
// "Foo_2Bar". A word starts at an underscore or a capital letter. An
// underscore before a small letter is dropped, and one at the start becomes
// "X". A dot, as in the name of a nested message, becomes an underscore,
// or nothing before a small letter. It has no acronyms: naming.GoName, which
// writes "AuthorID", is for code that is not protoc-gen-go's.
func CamelCase(s string) string {
	lower := func(c byte) bool { return 'a' <= c && c <= 'z' }
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		next := i+1 < len(s) && lower(s[i+1])
		switch {
		case c == '.' && next:
		case c == '.':
			b = append(b, '_')
		case c == '_' && (i == 0 || s[i-1] == '.'):
			b = append(b, 'X')
		case c == '_' && next:
		case '0' <= c && c <= '9':
			b = append(b, c)
		default:
			if lower(c) {
				c -= 'a' - 'A'
			}
			b = append(b, c)
			for ; i+1 < len(s) && lower(s[i+1]); i++ {
				b = append(b, s[i+1])
			}
		}
	}
	return string(b)
}

// Sanitized turns s into a Go identifier as protoc-gen-go does for a package
// name: what is neither a letter nor a digit becomes an underscore, and a
// keyword of Go, or a name that does not start with a letter, gets an
// underscore before it. "my-pkg" is "my_pkg" and "go" is "_go".
func Sanitized(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '_'
	}, s)
	if r, _ := utf8.DecodeRuneInString(s); token.Lookup(s).IsKeyword() || !unicode.IsLetter(r) {
		return "_" + s
	}
	return s
}

// trimEnumPrefix takes the name of an enum off the start of the name of one
// of its values, for strip_enum_prefix: prefix is the enum's name in small
// letters without underscores. The value's name comes back whole when it
// does not start with the prefix, or is nothing more than it.
func trimEnumPrefix(s, prefix string) string {
	whole := s
	for len(s) > 0 && len(prefix) > 0 {
		if s[0] == '_' {
			s = s[1:]
			continue
		}
		if unicode.ToLower(rune(s[0])) != rune(prefix[0]) {
			return whole
		}
		s, prefix = s[1:], prefix[1:]
	}
	if s = strings.TrimLeft(s, "_"); len(prefix) > 0 || s == "" {
		return whole
	}
	return s
}
