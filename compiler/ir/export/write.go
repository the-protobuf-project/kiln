package export

import (
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

func (w writer) node(n *ir.Node) node {
	out := node{Name: n.Name, Comment: n.Comment, Span: spanOf(n.Span), NameSpan: spanOf(n.NameSpan)}
	if n.File != w.in {
		out.File = w.m.Files[n.File].Name
	}
	for _, o := range n.Options {
		value := o.Raw
		if value == nil {
			value = []byte{} // written as "", not as null
		}
		out.Options = append(out.Options, option{Name: o.Name, Number: o.Number, Value: value, Span: spanOf(o.Span)})
	}
	return out
}

// spanOf returns s without its file, which the node or its file says, or nil
// when the place is not known.
func spanOf(s source.Span) *span {
	if !s.IsValid() {
		return nil
	}
	at := func(p source.Pos) position { return position{Line: p.Line, Column: p.Col, Offset: p.Offset} }
	return &span{Start: at(s.Start), End: at(s.End)}
}

func (w writer) message(i uint32) message {
	m := &w.m.Messages[i]
	out := message{
		node: w.node(&m.Node), Local: m.Local,
		Fields:     run(m.Fields, func(i uint32) field { return w.field(&w.m.Fields[i], m.Oneofs) }),
		Messages:   each(m.Nested, w.message),
		Enums:      each(m.Enums, w.enum),
		Extensions: each(m.Extensions, w.extension),
		Extendable: ranges(m.Extendable), Reserved: ranges(m.Reserved.Numbers), ReservedNames: m.Reserved.Names,
	}
	if !m.Resource.IsZero() {
		out.Resource = w.resource(m.Resource.Index)
	}
	for _, o := range m.Oneofs {
		out.Oneofs = append(out.Oneofs, oneof(o))
	}
	return out
}

func ranges(list []ir.Numbers) []numbers {
	var out []numbers
	for _, r := range list {
		out = append(out, numbers(r))
	}
	return out
}

// field returns f, which is in a message with the given oneofs.
func (w writer) field(f *ir.Field, oneofs []ir.Oneof) field {
	out := field{
		node: w.node(&f.Node), Number: f.Number, JSONName: f.JSONName,
		Type: f.Type.Scalar.String(), TypeName: w.name(f.Type.Ref), Cardinality: f.Card.String(),
		Behavior: f.Behavior.Names(),
		Required: f.Required, Expanded: f.Expanded, Delimited: f.Delimited,
	}
	if f.Card == ir.Map {
		out.MapKey = f.MapKey.String()
	}
	if f.Oneof > 0 && int(f.Oneof) <= len(oneofs) {
		out.Oneof = oneofs[f.Oneof-1].Name
	}
	if f.HasDefault {
		out.Default = &f.Default
	}
	if !f.Reference.IsZero() {
		out.Reference = &reference{Type: f.Reference.Type, ChildType: f.Reference.ChildType}
	}
	return out
}

func (w writer) extension(i uint32) field {
	x := &w.m.Extensions[i]
	out := w.field(&x.Field, nil)
	out.Extends = w.name(ir.Ref{Kind: ir.KindMessage, Index: x.Parent})
	return out
}

func (w writer) enum(i uint32) enum {
	e := &w.m.Enums[i]
	return enum{
		node: w.node(&e.Node), Local: e.Local, Closed: e.Closed,
		Values: run(e.Values, func(i uint32) enumValue {
			v := &w.m.EnumValues[i]
			out := enumValue{node: w.node(&v.Node), Number: v.Number}
			if v.HasJSONName {
				out.JSONName = &v.JSONName
			}
			return out
		}),
		Reserved: ranges(e.Reserved.Numbers), ReservedNames: e.Reserved.Names,
	}
}

func (w writer) service(i uint32) service {
	s := &w.m.Services[i]
	return service{node: w.node(&s.Node), DefaultHost: s.DefaultHost, OAuthScopes: s.OAuthScopes, Methods: run(s.Methods, w.method)}
}

func (w writer) method(i uint32) method {
	m := &w.m.Methods[i]
	out := method{
		node: w.node(&m.Node), Input: w.name(m.Input), Output: w.name(m.Output),
		ClientStreaming: m.ClientStreaming, ServerStreaming: m.ServerStreaming, Signatures: m.Signatures,
	}
	for _, h := range m.HTTP {
		out.HTTP = append(out.HTTP, httpRule(h))
	}
	if m.LongRunning != nil {
		out.LongRunning = &longRunning{ResponseType: m.LongRunning.ResponseType, MetadataType: m.LongRunning.MetadataType}
	}
	return out
}

func (w writer) resource(i uint32) *resource {
	r := &w.m.Resources[i]
	return &resource{node: w.node(&r.Node), Patterns: r.Patterns, Singular: r.Singular, Plural: r.Plural}
}
