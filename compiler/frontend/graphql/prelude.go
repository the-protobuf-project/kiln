package graphql

import (
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// preludeFile is the name of the file of the spec's own directives. It cannot
// be the name of a file that was read.
const preludeFile = "<built-in>"

// preludeText defines the directives that every schema has.
const preludeText = `
directive @deprecated(reason: String = "No longer supported") on FIELD_DEFINITION | ARGUMENT_DEFINITION | INPUT_FIELD_DEFINITION | ENUM_VALUE
directive @specifiedBy(url: String!) on SCALAR
directive @skip(if: Boolean!) on FIELD | FRAGMENT_SPREAD | INLINE_FRAGMENT
directive @include(if: Boolean!) on FIELD | FRAGMENT_SPREAD | INLINE_FRAGMENT
`

// prelude holds the definitions of preludeText.
var prelude, _ = parse(source.NewFile(preludeFile, []byte(preludeText)), &report{lower.NewReport(diag.Discard, "", "")})

// builtin reports whether d is one of the spec's own directives.
func builtin(d *definition) bool { return d.name.span.File == preludeFile }

// invalid returns an error of CodeInvalid.
func invalid(at source.Span, format string, args ...any) diag.Diagnostic {
	return diag.New(CodeInvalid, diag.Error, at, format, args...)
}
