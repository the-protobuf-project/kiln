package pattern

import (
	"fmt"
	"strings"
)

// Variable is one variable of a path template.
type Variable struct {
	// FieldPath names the request field the variable binds: "name", or
	// "book.name" for a field of a nested message.
	FieldPath string
	// Pattern is what the variable matches, as written after the "=":
	// "shelves/*/books/*". It is "*" when the variable has no "=".
	Pattern string
}

// Template is a parsed google.api.http path template.
type Template struct {
	// Variables is the template's variables in the order written.
	Variables []Variable
	// Verb is the custom verb after the colon: "archive" for
	// "/v1/{name=shelves/*}:archive". It is "" when there is none.
	Verb string
}

// ParseTemplate reads a path template such as
// "/v1/{name=shelves/*/books/*}:archive". The grammar is the one in
// google/api/http.proto:
//
//	Template  = "/" Segments [ ":" LITERAL ]
//	Segments  = Segment { "/" Segment }
//	Segment   = "*" | "**" | LITERAL | "{" FieldPath [ "=" Segments ] "}"
//	FieldPath = IDENT { "." IDENT }
//
// A variable may not hold another variable.
func ParseTemplate(s string) (Template, error) {
	var t Template
	fail := func(format string, args ...any) (Template, error) {
		return Template{}, fmt.Errorf("path template %q: %s", s, fmt.Sprintf(format, args...))
	}
	if !strings.HasPrefix(s, "/") {
		return fail("does not start with a slash")
	}
	rest := s[1:]
	// The verb follows the last colon, which lies outside every variable
	// and in the last segment.
	if i := strings.LastIndexByte(rest, ':'); i > strings.LastIndexAny(rest, "}/") {
		if t.Verb = rest[i+1:]; !literal(t.Verb) {
			return fail("%q is not a custom verb", t.Verb)
		}
		rest = rest[:i]
	}
	for {
		if rest == "" {
			return fail("empty segment")
		}
		end := strings.IndexByte(rest, '/')
		if rest[0] == '{' {
			if end = strings.IndexByte(rest, '}'); end < 0 {
				return fail("a variable is not closed")
			}
			v, err := variable(rest[1:end])
			if err != nil {
				return fail("%v", err)
			}
			t.Variables = append(t.Variables, v)
			end++
		} else {
			if end < 0 {
				end = len(rest)
			}
			if !matcher(rest[:end]) {
				return fail("%q is not a segment", rest[:end])
			}
		}
		if rest = rest[end:]; rest == "" {
			return t, nil
		}
		if rest[0] != '/' {
			return fail("want a slash before %q", rest)
		}
		rest = rest[1:]
	}
}

// variable reads the inside of one pair of braces.
func variable(inner string) (Variable, error) {
	path, pat, found := strings.Cut(inner, "=")
	for _, name := range strings.Split(path, ".") {
		if !ident(name) {
			return Variable{}, fmt.Errorf("%q is not a field path", path)
		}
	}
	if !found {
		return Variable{FieldPath: path, Pattern: "*"}, nil
	}
	for _, seg := range strings.Split(pat, "/") {
		if !matcher(seg) {
			return Variable{}, fmt.Errorf("variable %s: %q is not a segment", path, seg)
		}
	}
	return Variable{FieldPath: path, Pattern: pat}, nil
}

// matcher reports whether s is a segment with no variable: "*", "**" or a
// literal.
func matcher(s string) bool { return s == "*" || s == "**" || literal(s) }
