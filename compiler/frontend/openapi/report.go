package openapi

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The diagnostic codes of this package. The first group are errors: there is
// no graph without what they are about. The second group are warnings, and the
// graph says something else than the document does. The third are notes.
const (
	// CodeInput is a file that cannot be read.
	CodeInput = "openapi::input"
	// CodeSyntax is a file that is no valid YAML or JSON.
	CodeSyntax = "openapi::syntax"
	// CodeDuplicateKey is a key that an object has twice.
	CodeDuplicateKey = "openapi::duplicate-key"
	// CodeVersion is a document of a version that kiln does not read, such as
	// Swagger 2.0, or a file that is no OpenAPI document.
	CodeVersion = "openapi::version"
	// CodeInvalid is a part of a document that is not what OpenAPI asks for.
	CodeInvalid = "openapi::invalid"
	// CodeUnresolvedRef is a $ref to something that is not there.
	CodeUnresolvedRef = "openapi::unresolved-ref"
	// CodeRemoteRef is a $ref to a URL, which kiln does not fetch.
	CodeRemoteRef = "openapi::remote-ref"
	// CodeCycle is something that is defined as itself.
	CodeCycle = "openapi::cycle"

	// CodeUnsupported is something the graph cannot hold as it is meant, such
	// as a oneOf whose branches cannot be told apart.
	CodeUnsupported = "openapi::unsupported"
	// CodeConflict is a property that the parts of an allOf disagree about.
	CodeConflict = "openapi::conflict"

	// CodeDropped is something the graph has no place for. It is reported
	// once for each keyword, with how often it is there.
	CodeDropped = "openapi::dropped"
	// CodeRenamed is a name that was taken, so that the graph has another.
	CodeRenamed = "openapi::renamed"
)

// report passes diagnostics on. It gives each one only once, since a schema
// can be looked at in several places, and counts what is dropped.
type report struct {
	sink   diag.Sink
	seen   map[string]bool
	failed bool
	drops  []*dropped
	byText map[string]*dropped
}

// dropped is one thing that the graph has no place for.
type dropped struct {
	code string
	text string
	at   source.Span // the first place
	n    int
}

func newReport(sink diag.Sink) *report {
	return &report{sink: sink, seen: map[string]bool{}, byText: map[string]*dropped{}}
}

// add reports d unless it has been.
func (r *report) add(d diag.Diagnostic) {
	key := fmt.Sprint(d.Code, d.Span, d.Message)
	if r.seen[key] {
		return
	}
	r.seen[key] = true
	r.failed = r.failed || d.Severity == diag.Error
	r.sink.Report(d)
}

// errorf reports an error.
func (r *report) errorf(code string, at source.Span, format string, args ...any) {
	r.add(diag.New(code, diag.Error, at, format, args...))
}

// duplicate reports the second member with the key of first.
func (r *report) duplicate(second, first member) {
	r.add(diag.New(CodeDuplicateKey, diag.Error, second.at, "%q is there twice", second.key).WithLabel(first.at, "the first one"))
}

// unsupported reports something that the graph holds as instead.
func (r *report) unsupported(at source.Span, instead, format string, args ...any) {
	d := diag.New(CodeUnsupported, diag.Warning, at, format, args...)
	if instead != "" {
		d = d.WithNote("the API graph has %s here", instead)
	}
	r.add(d)
}

// drop counts something that is not in the graph. what names it.
func (r *report) drop(at source.Span, what string) {
	r.count(CodeDropped, at, "the API graph has no place for "+what)
}

// count reports message at the end: once, at the first place.
func (r *report) count(code string, at source.Span, message string) {
	place := fmt.Sprint(message, at)
	if r.seen[place] {
		return
	}
	r.seen[place] = true
	d := r.byText[message]
	if d == nil {
		d = &dropped{code: code, text: message, at: at}
		r.byText[message] = d
		r.drops = append(r.drops, d)
	} else if at.File < d.at.File || at.File == d.at.File && at.Start.Before(d.at.Start) {
		d.at = at
	}
	d.n++
}

// flush reports what was counted, and returns whether there was an error.
func (r *report) flush() bool {
	for _, one := range r.drops {
		d := diag.New(one.code, diag.Note, one.at, "%s", one.text)
		if one.code == CodeUnsupported {
			d.Severity = diag.Warning
		}
		if one.n > 1 {
			d = d.WithNote("this is the first of %d places", one.n)
		}
		r.add(d)
	}
	return r.failed
}

// unused counts the keys of n that are not in used, once. what names n.
func (c *compiler) unused(n *node, what string, used map[string]bool) {
	if n == nil || c.told[n] {
		return
	}
	c.told[n] = true
	for _, m := range n.members() {
		if !used[m.key] {
			c.rep.drop(m.at, m.key+" of "+what)
		}
	}
}

// expect reports whether n is of the kind given, or nil. It reports an error
// when it is another.
func (c *compiler) expect(n *node, what string, want kind) bool {
	if n == nil || n.kind == want {
		return true
	}
	c.rep.errorf(CodeInvalid, n.span, "%s must be %s, and this is %s", what, want, n.kind)
	return false
}
