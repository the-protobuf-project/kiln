package graphql

import (
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The diagnostic codes of this package. The first group are errors: there is
// no graph without what they are about. The second are warnings, and the graph
// says something else than the schema does. The third are notes.
const (
	// CodeInput is a file that cannot be read.
	CodeInput = "graphql::input"
	// CodeSyntax is text that is no GraphQL.
	CodeSyntax = "graphql::syntax"
	// CodeExecutable is an operation or a fragment: a query, and no schema.
	CodeExecutable = "graphql::executable"
	// CodeDuplicate is a name that is defined twice.
	CodeDuplicate = "graphql::duplicate"
	// CodeUndefined is a type that is used and defined nowhere.
	CodeUndefined = "graphql::undefined"
	// CodeInvalid is a schema that breaks a rule of the spec, such as an
	// input type as the type of an output field.
	CodeInvalid = "graphql::invalid"

	// CodeUnsupported is something the graph cannot hold as it is meant, or a
	// directive that the schema does not define.
	CodeUnsupported = "graphql::unsupported"

	// CodeDropped is something the graph has no place for. It is reported
	// once for each kind of thing, with how often it is there.
	CodeDropped = "graphql::dropped"
	// CodeRenamed is a name that was taken, so that the graph has another.
	CodeRenamed = "graphql::renamed"
)

// report is the shared report, and what only schemas have.
type report struct{ *lower.Report }

func newReport(sink diag.Sink) *report {
	return &report{lower.NewReport(sink, CodeDropped, CodeUnsupported)}
}

// duplicate reports that what is at second has the name of what is at first.
func (r *report) duplicate(second, first source.Span, format string, args ...any) {
	r.Add(diag.New(CodeDuplicate, diag.Error, second, format, args...).WithLabel(first, "the first one"))
}
