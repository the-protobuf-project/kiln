package view

import (
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Graph is what the page shows. web/src/graph.ts declares the same shape.
type Graph struct {
	Title string `json:"title"`
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// Node is one box: a service, a message or an enum.
type Node struct {
	Detail
	// Role is "service", "resource", "message", "enum", or "envelope" for
	// a message that is only the request or response of a method. The page
	// hides envelopes until they are asked for.
	Role string `json:"role"`
	// Hint tells nodes with the same name apart. It is where the node is
	// declared, such as "allocation.v1", and empty when its name is unique.
	Hint string `json:"hint,omitempty"`
	Rows []Row  `json:"rows"`
}

// Row is one line of a box: a method, a field or an enum value.
type Row struct {
	Detail
	// Type is what the row holds, such as "repeated Author".
	Type string `json:"type,omitempty"`
	// Tag is one short word about the row: its HTTP verb, a field
	// behaviour, or an enum value's number.
	Tag string `json:"tag,omitempty"`
}

// Edge is a line from a row, or from a whole box when Row is -1, to a box.
type Edge struct {
	From string `json:"from"`
	Row  int    `json:"row"`
	To   string `json:"to"`
	// Kind is "type" for a field's type, "reference" for a resource
	// reference, "acts" from a method to the resource it acts on, or to its
	// response when there is none, and "carries" from a method to its
	// request and response.
	Kind string `json:"kind"`
}

// builder makes a Graph.
type builder struct {
	facts *fact.Table
	m     *ir.Module
	keys  []string
	files map[ir.FileID]bool
	drawn map[Edge]bool // the edges of g, so that none is added twice
	g     *Graph
}

// New returns the graph of the declarations in files.
func New(facts *fact.Table, files []ir.FileID) *Graph {
	b := &builder{
		facts: facts, m: facts.Module(), keys: facts.Keys(),
		files: map[ir.FileID]bool{}, drawn: map[Edge]bool{},
		g: &Graph{Nodes: []Node{}, Edges: []Edge{}},
	}
	var packages []string
	for _, f := range files {
		b.files[f] = true
		packages = append(packages, b.m.Files[f].Package)
	}
	b.g.Title = title(packages)
	for i := range b.m.Services {
		b.service(ir.Ref{Kind: ir.KindService, Index: uint32(i)})
	}
	envelopes := b.envelopes()
	for i := range b.m.Messages {
		b.message(ir.Ref{Kind: ir.KindMessage, Index: uint32(i)}, envelopes)
	}
	for i := range b.m.Enums {
		b.enum(ir.Ref{Kind: ir.KindEnum, Index: uint32(i)})
	}
	b.hint()
	return b.g
}

// envelopes returns the messages that only carry something to or from a
// method: every request, and the response of a method that acts on a
// resource. A resource is never one, and neither is a message that a
// message outside the set holds.
func (b *builder) envelopes() map[ir.Ref]bool {
	out := map[ir.Ref]bool{}
	for i := range b.m.Methods {
		m := &b.m.Methods[i]
		out[m.Input] = true
		if on := b.ref("aip.resource", ir.Ref{Kind: ir.KindMethod, Index: uint32(i)}); !on.IsZero() {
			out[m.Output] = true
		}
	}
	for i := range b.m.Resources {
		delete(out, b.m.Resources[i].Message)
	}
	for changed := true; changed; {
		changed = false
		for i := range b.m.Fields {
			f := &b.m.Fields[i]
			if out[f.Type.Ref] && !out[ir.Ref{Kind: ir.KindMessage, Index: f.Parent}] {
				delete(out, f.Type.Ref)
				changed = true
			}
		}
	}
	return out
}

// shown reports whether the declaration at r is in one of the files.
func (b *builder) shown(r ir.Ref) bool {
	n := b.m.Node(r)
	return n != nil && b.files[n.File]
}

// service adds a service and the lines from its methods.
func (b *builder) service(r ir.Ref) {
	if !b.shown(r) {
		return
	}
	s := &b.m.Services[r.Index]
	n := Node{Detail: b.detail(r), Role: "service", Rows: []Row{}}
	for i := range int(s.Methods.Len) {
		at := ir.Ref{Kind: ir.KindMethod, Index: s.Methods.At(i)}
		m := &b.m.Methods[at.Index]
		row := Row{Detail: b.detail(at), Type: b.typeName(m.Output), Tag: "RPC"}
		if len(m.HTTP) > 0 {
			row.Tag = m.HTTP[0].Verb
		}
		n.Rows = append(n.Rows, row)
		b.methodEdges(n.ID, i, at, m)
	}
	b.g.Nodes = append(b.g.Nodes, n)
}

// message adds a message and the lines from its fields.
func (b *builder) message(r ir.Ref, envelopes map[ir.Ref]bool) {
	if !b.shown(r) {
		return
	}
	msg := &b.m.Messages[r.Index]
	n := Node{Detail: b.detail(r), Role: "message", Rows: []Row{}}
	switch {
	case !msg.Resource.IsZero():
		n.Role = "resource"
	case envelopes[r]:
		n.Role = "envelope"
	}
	for i := range int(msg.Fields.Len) {
		at := ir.Ref{Kind: ir.KindField, Index: msg.Fields.At(i)}
		f := &b.m.Fields[at.Index]
		n.Rows = append(n.Rows, Row{Detail: b.detail(at), Type: b.fieldType(f), Tag: behavior(f.Behavior)})
		b.edge(n.ID, i, f.Type.Ref, "type")
		b.edge(n.ID, i, b.resourceMessage(b.ref("aip.references", at)), "reference")
	}
	b.g.Nodes = append(b.g.Nodes, n)
}

// enum adds an enum.
func (b *builder) enum(r ir.Ref) {
	if !b.shown(r) {
		return
	}
	e := &b.m.Enums[r.Index]
	n := Node{Detail: b.detail(r), Role: "enum", Rows: []Row{}}
	for i := range int(e.Values.Len) {
		at := ir.Ref{Kind: ir.KindEnumValue, Index: e.Values.At(i)}
		n.Rows = append(n.Rows, Row{Detail: b.detail(at), Tag: number(b.m.EnumValues[at.Index].Number)})
	}
	b.g.Nodes = append(b.g.Nodes, n)
}
