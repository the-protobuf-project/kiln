// Package pattern parses the two path forms of the google.api options.
//
// A resource name pattern, from google.api.resource, says how the names of a
// resource are built: "shelves/{shelf}/books/{book}". Parse splits one into
// segments and answers the questions AIP-122 and AIP-156 ask about it: its
// parent, its collections, its variables and whether it is a singleton.
//
// A path template, from google.api.http, says which URL a method is served
// at: "/v1/{name=shelves/*/books/*}:archive". ParseTemplate reads one far
// enough to give its variables and its custom verb.
//
// Both functions return an error for input they cannot read. Neither panics.
package pattern

import (
	"fmt"
	"strings"
)

// Segment is one part of a resource name pattern, between two slashes.
type Segment struct {
	// Text is the segment as written: "shelves" or "{shelf}".
	Text string
	// Variables names the variables of the segment, in the order written.
	// It is empty for a literal. It holds more than one name only for a
	// segment such as "{book}~{chapter}", which AIP-122 allows.
	Variables []string
}

// IsVariable reports whether s holds a variable, not a literal.
func (s Segment) IsVariable() bool { return len(s.Variables) > 0 }

// Pattern is a parsed resource name pattern. The zero Pattern has no
// segments and is the parent of nothing.
type Pattern struct {
	// Segments is the pattern's segments in the order written.
	Segments []Segment
}

// separators are the characters AIP-122 allows between two variables of
// one segment.
const separators = "~-_."

// Parse reads a resource name pattern such as "shelves/{shelf}/books/{book}".
//
// A pattern is one or more segments separated by single slashes. A segment
// is a literal made of letters, digits and "-", "_", "." or "~", or one or
// more variables in braces, separated by one of those four characters. A
// variable name is a proto identifier and appears once in the pattern.
// Parse does not ask that literals and variables alternate.
func Parse(s string) (Pattern, error) {
	if s == "" {
		return Pattern{}, fmt.Errorf("pattern is empty")
	}
	var p Pattern
	seen := map[string]bool{}
	for _, text := range strings.Split(s, "/") {
		seg, err := segment(text)
		if err != nil {
			return Pattern{}, fmt.Errorf("pattern %q: %w", s, err)
		}
		for _, v := range seg.Variables {
			if seen[v] {
				return Pattern{}, fmt.Errorf("pattern %q: variable %q appears twice", s, v)
			}
			seen[v] = true
		}
		p.Segments = append(p.Segments, seg)
	}
	return p, nil
}

// segment reads one segment of a resource name pattern.
func segment(text string) (Segment, error) {
	seg := Segment{Text: text}
	if text == "" {
		return seg, fmt.Errorf("empty segment")
	}
	if !strings.ContainsAny(text, "{}") {
		if !literal(text) {
			return seg, fmt.Errorf("segment %q has a character a literal may not hold", text)
		}
		return seg, nil
	}
	for rest := text; ; {
		end := strings.IndexByte(rest, '}')
		if rest[0] != '{' || end < 0 {
			return seg, fmt.Errorf("segment %q: a variable is written {name}", text)
		}
		if !ident(rest[1:end]) {
			return seg, fmt.Errorf("segment %q: %q is not a variable name", text, rest[1:end])
		}
		seg.Variables = append(seg.Variables, rest[1:end])
		if rest = rest[end+1:]; rest == "" {
			return seg, nil
		}
		if len(rest) < 2 || !strings.Contains(separators, rest[:1]) {
			return seg, fmt.Errorf("segment %q: two variables are separated by one of %q", text, separators)
		}
		rest = rest[1:]
	}
}

// literal reports whether s can be a literal segment: it is not empty and
// holds only letters, digits and the separator characters.
func literal(s string) bool {
	for i := 0; i < len(s); i++ {
		if !alnum(s[i]) && !strings.Contains(separators, s[i:i+1]) {
			return false
		}
	}
	return s != ""
}

// ident reports whether s is a proto identifier: a letter or underscore,
// then letters, digits and underscores.
func ident(s string) bool {
	for i := 0; i < len(s); i++ {
		if !alnum(s[i]) && s[i] != '_' {
			return false
		}
	}
	return s != "" && (s[0] < '0' || s[0] > '9')
}

// alnum reports whether c is an ASCII letter or digit.
func alnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
