// Package text prints and parses the text form of the level 1 IR.
//
// The text form is canonical and byte-stable: the same Module always prints
// the same bytes, so tests assert on it and diffs of it are meaningful. It
// is line-oriented. Each line is a keyword and its arguments, and two
// spaces of indentation put a line inside the one above:
//
//	file acme/library/v1/library.proto
//	  package acme.library.v1
//	  syntax proto3
//	  message acme.library.v1.Book
//	    doc "A book in the library."
//	    resource library.acme.com/Book
//	      pattern shelves/{shelf}/books/{book}
//	    field name 1 string json=name behavior=identifier
//	  service acme.library.v1.LibraryService
//	    method GetBook
//	      input .acme.library.v1.GetBookRequest
//	      output .acme.library.v1.Book
//	      http GET /v1/{name=shelves/*/books/*}
//
// What only proto2 and the editions have is written the same way for both: on
// a field "wire=required", "wire=expanded" and "wire=delimited" and its
// default, on an enum "closed", and extensions as lines of their own.
//
// Messages, enums, services and extensions are written with their full names. Fields,
// enum values and methods are written with their short names. A type that
// is a message or an enum is written with a leading dot. An argument that
// is empty or holds a space or a quote is written as a Go string literal.
// A line that starts with # is a comment.
//
// The text form does not carry spans, so a parsed Module has none. Printing
// a parsed Module gives back the text it was parsed from.
package text

import (
	"strconv"
	"unicode"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// behaviors names each bit of ir.Behavior, lowest bit first.
var behaviors = [...]string{
	"required", "output_only", "input_only", "immutable",
	"optional", "unordered_list", "non_empty_default", "identifier",
}

// scalars maps a proto keyword to its scalar type.
var scalars = func() map[string]ir.Scalar {
	out := map[string]ir.Scalar{}
	for s := ir.Double; s <= ir.Bytes; s++ {
		out[s.String()] = s
	}
	return out
}()

// atom returns s as one argument: as it is when that is unambiguous, and as
// a Go string literal otherwise.
func atom(s string) string {
	if s == "" {
		return `""`
	}
	for _, r := range s {
		if r <= ' ' || r == '"' || r == '\\' || !unicode.IsPrint(r) {
			return strconv.Quote(s)
		}
	}
	return s
}

// unquote reverses atom.
func unquote(s string) string {
	if len(s) > 0 && s[0] == '"' {
		if v, err := strconv.Unquote(s); err == nil {
			return v
		}
	}
	return s
}

// join returns scope.name, or name alone when there is no scope.
func join(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "." + name
}
