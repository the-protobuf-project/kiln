package view

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// maxSource is the most lines of source shown for one declaration.
const maxSource = 60

// Detail is what the side panel says about a declaration.
type Detail struct {
	// ID is the kind and the full name, such as "message:acme.v1.Book".
	ID   string `json:"id"`
	Name string `json:"name"`
	Full string `json:"full"`
	// Comment is the declaration's comment.
	Comment string `json:"comment,omitempty"`
	// At is where it is declared, as "path:line:column".
	At     string `json:"at,omitempty"`
	Source string `json:"source,omitempty"`
	// Props are short facts of level 1 itself, such as the HTTP rule.
	Props []Prop `json:"props,omitempty"`
	Facts []Fact `json:"facts,omitempty"`
}

// Prop is a name and a value.
type Prop struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Fact is the answer to one fact key.
type Fact struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	// From is "default", "derived", "annotation" or "overlay".
	From string `json:"from"`
	Rule string `json:"rule,omitempty"`
	At   string `json:"at,omitempty"`
	// Reads lists the facts this one was derived from: KEY for one of the
	// same node, KEY@NODE for one of another.
	Reads []string `json:"reads,omitempty"`
}

// id returns the id of the node at r.
func id(m *ir.Module, r ir.Ref) string { return r.Kind.String() + ":" + m.Node(r).Name }

// detail describes the node at r. A message that is a resource also gets
// what is known about the resource.
func (b *builder) detail(r ir.Ref) Detail {
	n := b.m.Node(r)
	d := Detail{ID: id(b.m, r), Name: n.Short(), Full: n.Name, Comment: n.Comment, Source: b.source(n)}
	if n.Span.IsValid() {
		d.At = n.Span.String()
	}
	d.Facts = b.factsOf(r)
	switch r.Kind {
	case ir.KindMethod:
		d.Props = methodProps(b, &b.m.Methods[r.Index])
	case ir.KindField:
		d.Props = []Prop{{"number", number(b.m.Fields[r.Index].Number)}}
	case ir.KindService:
		if host := b.m.Services[r.Index].DefaultHost; host != "" {
			d.Props = []Prop{{"host", host}}
		}
	case ir.KindMessage:
		if at := b.m.Messages[r.Index].Resource; !at.IsZero() {
			res := &b.m.Resources[at.Index]
			d.Props = append(d.Props, Prop{"resource", res.Name})
			for _, p := range res.Patterns {
				d.Props = append(d.Props, Prop{"pattern", p})
			}
			d.Facts = append(d.Facts, b.factsOf(at)...)
		}
	}
	return d
}

// methodProps lists the request, the response, the HTTP rules and the
// signatures of m.
func methodProps(b *builder, m *ir.Method) []Prop {
	stream := func(on bool, name string) string {
		if on {
			return "stream " + name
		}
		return name
	}
	out := []Prop{
		{"request", stream(m.ClientStreaming, b.typeName(m.Input))},
		{"response", stream(m.ServerStreaming, b.typeName(m.Output))},
	}
	for _, h := range m.HTTP {
		out = append(out, Prop{"http", h.Verb + " " + h.Path})
	}
	for _, s := range m.Signatures {
		out = append(out, Prop{"signature", strings.Join(s, ", ")})
	}
	if m.LongRunning != nil {
		out = append(out, Prop{"result", m.LongRunning.ResponseType})
	}
	return out
}

// factsOf answers every key that is about nodes of r's kind. The comment is
// left out of the keys about any node, because the panel shows it already.
func (b *builder) factsOf(r ir.Ref) []Fact {
	var out []Fact
	for _, key := range b.keys {
		if kind, _ := b.facts.Kind(key); kind != r.Kind {
			continue
		}
		info, _ := b.facts.Explain(key, r)
		if info.Source == fact.Unset {
			continue
		}
		f := Fact{Key: key, Value: b.facts.Format(info.Value), From: info.Source.String(), Rule: info.Rule}
		if info.Span.IsValid() {
			f.At = info.Span.String()
		}
		for _, read := range info.Reads {
			id := read.ID
			if read.Ref != r {
				id += "@" + b.facts.Format(read.Ref)
			}
			f.Reads = append(f.Reads, id)
		}
		out = append(out, f)
	}
	return out
}

// source returns the text of n's declaration with its indentation removed,
// cut after maxSource lines.
func (b *builder) source(n *ir.Node) string {
	if b.m.Sources == nil || !n.Span.IsValid() {
		return ""
	}
	f := b.m.Sources.Get(n.Span.File)
	if f == nil {
		return ""
	}
	lines := strings.Split(f.Text(n.Span), "\n")
	first := f.Line(n.Span.Start.Line)
	indent := first[:len(first)-len(strings.TrimLeft(first, " \t"))]
	for i := range lines {
		lines[i] = strings.TrimPrefix(lines[i], indent)
	}
	if len(lines) > maxSource {
		lines = append(lines[:maxSource], "...")
	}
	return strings.Join(lines, "\n")
}
