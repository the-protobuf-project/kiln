package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// question is what --explain asks: a fact key and the node it is about.
type question struct{ key, node string }

// parseQuestion reads the --explain value, KEY@NODE. An empty value asks
// nothing.
func parseQuestion(v string) (question, error) {
	if v == "" {
		return question{}, nil
	}
	key, node, _ := strings.Cut(v, "@")
	if key == "" || node == "" {
		return question{}, fmt.Errorf("--explain takes KEY@NODE, such as aip.read_only@acme.library.v1.LibraryService.GetBook; --print=fact-keys lists the keys")
	}
	return question{key, node}, nil
}

// answer prints the fact q asks about. The node is the full name of a
// declaration, a resource type, or the path of a file.
func (q question) answer(w io.Writer, res *driver.Result) error {
	r, ok := find(res.Module, q.node)
	if !ok {
		return fmt.Errorf("no node named %q", q.node)
	}
	info, ok := res.Facts.Explain(q.key, r)
	if !ok {
		return fmt.Errorf("no fact key %q; --print=fact-keys lists them", q.key)
	}
	explain(w, res.Module, info)
	return nil
}

// find looks name up as a declaration, then a resource type, then a file.
func find(m *ir.Module, name string) (ir.Ref, bool) {
	if r, ok := m.Lookup(name); ok {
		return r, true
	}
	if r, ok := m.Resource(name); ok {
		return r, true
	}
	return m.FileByPath(name)
}

// explain prints one fact with its provenance.
func explain(w io.Writer, m *ir.Module, info fact.Info) {
	fmt.Fprintf(w, "%s of %s %s\n", info.ID, info.Ref.Kind, m.Node(info.Ref).Name)
	if info.Source == fact.Unset {
		fmt.Fprintln(w, "  value   none: nothing answers this fact")
		return
	}
	fmt.Fprintf(w, "  value   %s\n", value(m, info.Value))
	from := info.Source.String()
	if info.Rule != "" {
		from += ", rule " + info.Rule
	}
	if info.Span.IsValid() {
		from += ", at " + info.Span.String()
	}
	fmt.Fprintf(w, "  from    %s\n", from)
	if info.Redundant {
		fmt.Fprintln(w, "  note    the annotation says what would be derived anyway; it can be deleted")
	}
	for _, read := range info.Reads {
		fmt.Fprintf(w, "  reads   %s of %s\n", read.ID, name(m, read.Ref))
	}
}

// value formats a fact's value. A reference to a node prints as its name.
func value(m *ir.Module, v any) string {
	if r, ok := v.(ir.Ref); ok {
		return name(m, r)
	}
	return fmt.Sprintf("%v", v)
}

// name returns the name of the node at r, or "none" when r points at nothing.
func name(m *ir.Module, r ir.Ref) string {
	if n := m.Node(r); n != nil {
		return n.Name
	}
	return "none"
}
