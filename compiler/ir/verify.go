package ir

import (
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Diagnostic codes Verify reports. Each one means a bug in whatever built
// the module, never a mistake in the user's source.
const (
	// CodeDuplicateName is reported when two nodes share a name.
	CodeDuplicateName = "kiln::ir::duplicate-name"
	// CodeBadRef is reported when a node points outside the module, or at
	// a node of the wrong kind.
	CodeBadRef = "kiln::ir::bad-ref"
	// CodeBadSpan is reported when a span ends before it starts, runs past
	// the end of its file, or a name span lies outside its declaration.
	CodeBadSpan = "kiln::ir::bad-span"
)

// Verify checks that m is well formed and reports every fault to out as an
// error: every reference resolves to a node of the right kind, every child
// range lies inside its slice and its children point back at their parent,
// every name is unique, and every span lies inside its file. Passes run it
// on their result in debug builds.
func Verify(m *Module, out diag.Sink) {
	v := verifier{m: m, out: out}
	m.once.Do(m.index)
	for _, r := range m.dups {
		n := m.Node(r)
		v.report(n, CodeDuplicateName, "%s %q is declared more than once", r.Kind, n.Name)
	}
	for _, k := range Kinds() {
		for i := range m.Count(k) {
			v.node(m.Node(Ref{Kind: k, Index: uint32(i)}))
		}
	}
	v.files()
	v.messages()
	v.fields()
	v.enums()
	v.services()
	v.resources()
	v.extensions()
}

// verifier carries the module and the sink through the checks.
type verifier struct {
	m   *Module
	out diag.Sink
}

// report sends one error about node n.
func (v *verifier) report(n *Node, code, format string, args ...any) {
	span := n.NameSpan
	if !span.IsValid() {
		span = n.Span
	}
	v.out.Report(diag.New(code, diag.Error, span, format, args...))
}

// node checks the parts every node shares: its file and its spans.
func (v *verifier) node(n *Node) {
	if int(n.File) >= len(v.m.Files) {
		v.report(n, CodeBadRef, "%q is in file %d, but the module has %d files", n.Name, n.File, len(v.m.Files))
	}
	v.span(n, n.Span, "span")
	v.span(n, n.NameSpan, "name span")
	if n.Span.IsValid() && n.NameSpan.IsValid() && !n.Span.Contains(n.NameSpan) {
		v.report(n, CodeBadSpan, "name span of %q lies outside its declaration", n.Name)
	}
	for _, o := range n.Options {
		v.span(n, o.Span, "span of option "+o.Name)
	}
}

// span checks one span of n. An invalid span means "unknown" and passes.
func (v *verifier) span(n *Node, s source.Span, what string) {
	if !s.IsValid() {
		return
	}
	if s.End.IsValid() && s.End.Before(s.Start) {
		v.report(n, CodeBadSpan, "%s of %q ends before it starts", what, n.Name)
	}
	if f := v.m.Sources.Get(s.File); f != nil && s.End.Offset > len(f.Content) {
		v.report(n, CodeBadSpan, "%s of %q runs past the end of %s", what, n.Name, s.File)
	}
}

// ref checks that r points at a node of kind want. The zero Ref passes
// only when optional is true.
func (v *verifier) ref(n *Node, r Ref, want Kind, optional bool, what string) {
	switch {
	case r.IsZero() && optional:
	case r.Kind != want:
		v.report(n, CodeBadRef, "%s of %q is a %s, want a %s", what, n.Name, r.Kind, want)
	case !v.m.Has(r):
		v.report(n, CodeBadRef, "%s of %q is %s %d, but the module has %d", what, n.Name, want, r.Index, v.m.Count(want))
	}
}

// indexes checks a list of indexes into the slice of kind k.
func (v *verifier) indexes(n *Node, list []uint32, k Kind, what string) {
	for _, i := range list {
		v.ref(n, Ref{Kind: k, Index: i}, k, false, what)
	}
}

// children checks that r lies inside the slice of kind k and returns
// whether it does, so the caller can go on to check each child.
func (v *verifier) children(n *Node, r Range, k Kind, what string) bool {
	if uint64(r.Start)+uint64(r.Len) > uint64(v.m.Count(k)) {
		v.report(n, CodeBadRef, "%s of %q are %d..%d, but the module has %d", what, n.Name, r.Start, r.End(), v.m.Count(k))
		return false
	}
	return true
}
