// Package export writes the facts of a module as JSON, for programs that are
// not part of kiln: code generators, clients, scripts. It is what
// "kiln --emit=facts" prints, and docs/facts.md describes it for the people
// who write those programs.
//
// The format has a version. Within one version, members and fact keys are only
// added: a reader ignores what it does not know. Anything else needs a new
// version.
package export

import (
	"bytes"
	"encoding/json"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Version names the format. Its types are in package factsv1 of the abi
// module, which plugins import, so kiln and its plugins share one definition.
const Version = factsv1.Version

// JSON returns the facts of the nodes declared in files, or of every node
// when files is nil. The nodes are in module order, one kind after the other.
// Every registered key that applies to a node is there, unless it is a
// required one that nothing answers.
func JSON(t *fact.Table, files []ir.FileID) ([]byte, error) {
	doc, err := document(t, files)
	if err != nil {
		return nil, err
	}
	return encode(doc, "  ")
}

// encode writes v as JSON with < and > as they are, indented by indent, or
// on one line when indent is "".
func encode(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	err := enc.Encode(v)
	return buf.Bytes(), err
}

// document gathers what JSON writes.
func document(t *fact.Table, files []ir.FileID) (factsv1.Document, error) {
	m := t.Module()
	in := map[ir.FileID]bool{}
	for _, f := range files {
		in[f] = true
	}
	doc := factsv1.Document{Version: Version, Nodes: []factsv1.Node{}}
	for _, k := range ir.Kinds() {
		for i := range m.Count(k) {
			r := ir.Ref{Kind: k, Index: uint32(i)}
			if files == nil || in[m.Node(r).File] {
				f, err := facts(t, r)
				if err != nil {
					return doc, err
				}
				doc.Nodes = append(doc.Nodes, factsv1.Node{Name: nameOf(m, r), Facts: f})
			}
		}
	}
	return doc, nil
}

// nameOf returns the Name of the node at r, which exists.
func nameOf(m *ir.Module, r ir.Ref) factsv1.Name {
	n := m.Node(r)
	return factsv1.Name{Kind: r.Kind.String(), Name: n.Name, File: m.Files[n.File].Name}
}

// facts returns the facts of the node at r.
func facts(t *fact.Table, r ir.Ref) (map[string]factsv1.Fact, error) {
	out := map[string]factsv1.Fact{}
	for _, id := range t.Keys() {
		if kind, _ := t.Kind(id); kind != ir.KindInvalid && kind != r.Kind {
			continue
		}
		info, ok := t.Explain(id, r)
		if !ok || info.Source == fact.Unset {
			continue
		}
		value, err := encode(plain(t.Module(), info.Value), "")
		if err != nil {
			return nil, err
		}
		out[id] = factsv1.Fact{Value: bytes.TrimSuffix(value, []byte("\n")), Source: info.Source.String(), Rule: info.Rule, At: position(info.Span)}
	}
	return out, nil
}

// position returns where s starts, or nil when it is nowhere.
func position(s source.Span) *factsv1.Position {
	if !s.IsValid() {
		return nil
	}
	return &factsv1.Position{File: s.File, Line: s.Start.Line, Column: s.Start.Col}
}
