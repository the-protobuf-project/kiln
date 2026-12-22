package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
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
	// Swagger 1.2 or OpenAPI 4.0, or a file that is no OpenAPI document.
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
	// CodeKept is something that the graph keeps in a member of its own, such
	// as the 101 response of an operation, and not as the rest of the document.
	CodeKept = "openapi::kept"
)

// report is the shared report, and what only documents have.
type report struct{ *lower.Report }

func newReport(sink diag.Sink) *report {
	return &report{lower.NewReport(sink, CodeDropped, CodeUnsupported)}
}

// duplicate reports the second member with the key of first.
func (r *report) duplicate(second, first member) {
	r.Add(diag.New(CodeDuplicateKey, diag.Error, second.at, "%q is there twice", second.key).WithLabel(first.at, "the first one"))
}

// unused counts the keys of n that are not in used, once. what names n.
func (c *compiler) unused(n *node, what string, used map[string]bool) {
	c.scan(n, what, used, false)
}

// unusedKeep is unused for an object whose "x-" keys the graph can keep: they
// are no note, unless nothing takes them; see attach and stray.
func (c *compiler) unusedKeep(n *node, what string, used map[string]bool) {
	c.scan(n, what, used, true)
}

// scan is unused, with keep set when "x-" keys are left to attach.
func (c *compiler) scan(n *node, what string, used map[string]bool, keep bool) {
	if n == nil || c.told[n] {
		return
	}
	c.told[n] = true
	if keep {
		c.keepers = append(c.keepers, keeper{n, what})
	}
	for _, m := range n.members() {
		if keep && strings.HasPrefix(m.key, "x-") {
			continue
		}
		if !used[m.key] {
			c.rep.Drop(m.at, m.key+" of "+what)
		}
	}
}

// expect reports whether n is of the kind given, or nil. It reports an error
// when it is another.
func (c *compiler) expect(n *node, what string, want kind) bool {
	if n == nil || n.kind == want {
		return true
	}
	c.rep.Errorf(CodeInvalid, n.span, "%s must be %s, and this is %s", what, want, n.kind)
	return false
}
