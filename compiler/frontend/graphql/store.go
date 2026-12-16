package graphql

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// file stores what the file called name declares, and what it imports.
func (l *layout) file(name string) {
	f := &l.m.Files[l.ids[name]]
	for _, d := range l.top[name] {
		if d.isEnum {
			f.Enums = append(f.Enums, d.ref.Index)
		} else {
			f.Messages = append(f.Messages, d.ref.Index)
		}
		l.decl(d, ir.Ref{})
	}
	for _, s := range l.c.services {
		if s.span.File == name {
			f.Services = append(f.Services, uint32(len(l.m.Services)))
			l.service(s)
		}
	}
	for _, to := range sortedKeys(l.refs[name]) {
		f.Imports = append(f.Imports, l.ids[to])
	}
}

// node returns the shared part of something. Its file is the one it is
// written in, which for a field of an extension is not that of its message.
func (l *layout) node(name, comment string, at, span source.Span, options []ir.Option) ir.Node {
	return ir.Node{Name: name, File: l.ids[span.File], Span: span, NameSpan: at, Comment: comment, Options: options}
}

// decl stores d and what is nested in it.
func (l *layout) decl(d *decl, parent ir.Ref) {
	if d.isEnum {
		l.enum(d, parent)
		return
	}
	msg := ir.Message{Node: l.node(d.full, d.comment, d.at, d.span, d.options), Parent: parent}
	msg.Fields = ir.Range{Start: uint32(len(l.m.Fields)), Len: uint32(len(d.fields))}
	for _, name := range d.oneofs {
		msg.Oneofs = append(msg.Oneofs, ir.Oneof{Name: name})
	}
	for _, f := range d.fields {
		out := ir.Field{
			Node:   l.node(d.full+"."+f.name, f.comment, f.at, f.span, f.options),
			Parent: d.ref.Index, Number: f.number, Type: ir.Type{Scalar: f.scalar}, Card: f.card,
			Oneof: f.oneof, JSONName: f.json, Behavior: f.behavior,
		}
		if f.decl != nil {
			out.Type.Ref = f.decl.ref
		}
		if f.def != nil {
			out.HasDefault, out.Default = true, f.def.text
			if f.scalar == ir.EnumType {
				out.Default = short(f.decl.value(f.def.text).assigned)
			}
		}
		l.m.Fields = append(l.m.Fields, out)
	}
	l.m.Messages = append(l.m.Messages, msg)
	var nested, enums []uint32
	for _, n := range inOrder(d.nested) {
		if n.isEnum {
			enums = append(enums, n.ref.Index)
		} else {
			nested = append(nested, n.ref.Index)
		}
		l.decl(n, d.ref)
	}
	l.m.Messages[d.ref.Index].Nested, l.m.Messages[d.ref.Index].Enums = nested, enums
}

// value returns the value of the enum d that is json in JSON.
func (d *decl) value(json string) *outValue {
	for _, v := range d.values {
		if v.json == json {
			return v
		}
	}
	return &outValue{assigned: json}
}

// enum stores the enum d. It is closed: GraphQL refuses a value that the enum
// does not have.
func (l *layout) enum(d *decl, parent ir.Ref) {
	e := ir.Enum{Node: l.node(d.full, d.comment, d.at, d.span, d.options), Parent: parent, Closed: true}
	e.Values = ir.Range{Start: uint32(len(l.m.EnumValues)), Len: uint32(len(d.values))}
	for _, v := range d.values {
		out := ir.EnumValue{Node: l.node(v.assigned, v.comment, v.at, v.span, v.options), Parent: d.ref.Index, Number: v.number}
		if v.json != short(v.assigned) {
			out.JSONName, out.HasJSONName = v.json, true
		}
		l.m.EnumValues = append(l.m.EnumValues, out)
	}
	l.m.Enums = append(l.m.Enums, e)
}

// short returns the last part of a full name.
func short(name string) string { return name[strings.LastIndexByte(name, '.')+1:] }

// service stores s and its methods.
func (l *layout) service(s *service) {
	index := uint32(len(l.m.Services))
	l.m.Services = append(l.m.Services, ir.Service{
		Node:    l.node(s.full, s.comment, s.at, s.span, nil),
		Methods: ir.Range{Start: uint32(len(l.m.Methods)), Len: uint32(len(s.methods))},
	})
	for _, m := range s.methods {
		l.m.Methods = append(l.m.Methods, ir.Method{
			Node: l.node(m.full, m.comment, m.at, m.span, m.options), Parent: index,
			Input: m.in.ref, Output: m.out.ref, ServerStreaming: m.stream,
		})
	}
}
