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
	explain(w, res, info)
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
func explain(w io.Writer, res *driver.Result, info fact.Info) {
	m, format := res.Module, res.Facts.Format
	fmt.Fprintf(w, "%s of %s %s\n", info.ID, info.Ref.Kind, m.Node(info.Ref).Name)
	if info.Source == fact.Unset {
		fmt.Fprintln(w, "  value   none: nothing answers this fact")
		return
	}
	fmt.Fprintf(w, "  value   %s\n", format(info.Value))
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
		fmt.Fprintf(w, "  reads   %s of %s\n", read.ID, format(read.Ref))
	}
}
