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

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Version names the format.
const Version = "kiln.facts.v1"

// Document is the whole output.
type Document struct {
	Version string `json:"version"`
	Nodes   []Node `json:"nodes"`
}

// Name says which node is meant. The file is needed because a resource type
// can be declared in more than one.
type Name struct {
	Kind ir.Kind `json:"kind"`
	Name string  `json:"name"`
	File string  `json:"file"`
}

// Node is one declaration and its facts, by key.
type Node struct {
	Name
	Facts map[string]Fact `json:"facts"`
}

// Fact is one answer and where it came from.
type Fact struct {
	// Value is the answer as plain JSON data. A node is a Name, and null
	// when there is none.
	Value any `json:"value"`
	// Source is "default", "derived", "annotation" or "overlay".
	Source string `json:"source"`
	// Rule is the id of the rule that derived the value.
	Rule string `json:"rule,omitempty"`
	// At is where an annotation or an overlay is written.
	At *Position `json:"at,omitempty"`
}

// Position is a place in a file. Line and Column count from 1.
type Position struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// JSON returns the facts of the nodes declared in files, or of every node
// when files is nil. The nodes are in module order, one kind after the other.
// Every registered key that applies to a node is there, unless it is a
// required one that nothing answers.
func JSON(t *fact.Table, files []ir.FileID) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(document(t, files))
	return buf.Bytes(), err
}

// document gathers what JSON writes.
func document(t *fact.Table, files []ir.FileID) Document {
	m := t.Module()
	in := map[ir.FileID]bool{}
	for _, f := range files {
		in[f] = true
	}
	doc := Document{Version: Version, Nodes: []Node{}}
	for k := ir.KindFile; k <= ir.KindResource; k++ {
		for i := range m.Count(k) {
			r := ir.Ref{Kind: k, Index: uint32(i)}
			if files == nil || in[m.Node(r).File] {
				doc.Nodes = append(doc.Nodes, Node{nameOf(m, r), facts(t, r)})
			}
		}
	}
	return doc
}

// nameOf returns the Name of the node at r, which exists.
func nameOf(m *ir.Module, r ir.Ref) Name {
	n := m.Node(r)
	return Name{Kind: r.Kind, Name: n.Name, File: m.Files[n.File].Name}
}

// facts returns the facts of the node at r.
func facts(t *fact.Table, r ir.Ref) map[string]Fact {
	out := map[string]Fact{}
	for _, id := range t.Keys() {
		if kind, _ := t.Kind(id); kind != ir.KindInvalid && kind != r.Kind {
			continue
		}
		info, ok := t.Explain(id, r)
		if !ok || info.Source == fact.Unset {
			continue
		}
		out[id] = Fact{Value: plain(t.Module(), info.Value), Source: info.Source.String(), Rule: info.Rule, At: position(info.Span)}
	}
	return out
}

// position returns where s starts, or nil when it is nowhere.
func position(s source.Span) *Position {
	if !s.IsValid() {
		return nil
	}
	return &Position{File: s.File, Line: s.Start.Line, Column: s.Start.Col}
}
