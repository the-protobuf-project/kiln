package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// node returns the shared part of something. Its file is the one it is written
// in, which for a property that comes from an allOf can be another than that of
// its message.
func (l *layout) node(name, comment string, at, span source.Span, options []ir.Option) ir.Node {
	return ir.Node{Name: name, File: l.ids[l.c.byName[span.File]], Span: span, NameSpan: at, Comment: comment, Options: options}
}

// decl stores d and what is nested in it. uses is told of every type.
func (l *layout) decl(d *decl, parent ir.Ref, uses func(typ)) {
	if d.isEnum {
		l.enum(d, parent)
		return
	}
	msg := ir.Message{Node: l.node(d.full, d.comment, d.at, d.span, d.options), Parent: parent}
	msg.Fields = ir.Range{Start: uint32(len(l.m.Fields)), Len: uint32(len(d.fields))}
	for _, name := range d.oneofs {
		msg.Oneofs = append(msg.Oneofs, ir.Oneof{Node: ir.Node{Name: name}})
	}
	for _, f := range d.fields {
		uses(f.typ)
		out := ir.Field{
			Node:   l.node(d.full+"."+f.name, f.comment, f.at, f.span, f.options),
			Parent: d.ref.Index, Number: f.number, Type: l.typ(f.typ), Card: f.card,
			Oneof: f.oneof, JSONName: f.json, Behavior: f.behavior,
		}
		if f.card == ir.Map {
			out.MapKey = ir.String
		}
		if f.fallback != nil {
			out.HasDefault, out.Default = true, f.fallback.text
			if f.scalar == ir.EnumType {
				out.Default = short(f.decl.valueOf(f.fallback.text).assigned)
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
		l.decl(n, d.ref, uses)
	}
	l.m.Messages[d.ref.Index].Nested, l.m.Messages[d.ref.Index].Enums = nested, enums
}

// enum stores the enum d. It is closed: a schema with an enum allows no value
// that is not in it.
func (l *layout) enum(d *decl, parent ir.Ref) {
	e := ir.Enum{Node: l.node(d.full, d.comment, d.at, d.span, d.options), Parent: parent, Closed: true}
	e.Values = ir.Range{Start: uint32(len(l.m.EnumValues)), Len: uint32(len(d.values))}
	for _, v := range d.values {
		out := ir.EnumValue{Node: l.node(v.assigned, v.comment, v.span, v.span, nil), Parent: d.ref.Index, Number: v.number}
		if v.json != short(v.assigned) {
			out.JSONName, out.HasJSONName = v.json, true
		}
		l.m.EnumValues = append(l.m.EnumValues, out)
	}
	l.m.Enums = append(l.m.Enums, e)
}

// short returns the last part of a full name.
func short(name string) string { return name[strings.LastIndexByte(name, '.')+1:] }

// typ returns the type of t in the graph.
func (l *layout) typ(t typ) ir.Type {
	out := ir.Type{Scalar: t.scalar}
	switch {
	case t.known != "":
		out.Ref = l.known[t.known]
	case t.decl != nil:
		out.Ref = t.decl.ref
	}
	return out
}

// service stores s and its methods.
func (l *layout) service(s *service, uses func(typ)) {
	index := uint32(len(l.m.Services))
	l.m.Services = append(l.m.Services, ir.Service{
		Node: l.node(s.full, s.comment, s.at, s.span, nil), DefaultHost: s.host,
		Methods: ir.Range{Start: uint32(len(l.m.Methods)), Len: uint32(len(s.methods))},
	})
	for _, m := range s.methods {
		uses(m.out)
		var options []ir.Option
		if m.deprecated != nil {
			options = append(options, flag("deprecated", 33, m.deprecated))
		}
		rule := ir.HTTPRule{Verb: m.verb, Path: m.template()}
		if m.body != nil {
			rule.Body = m.body.name
		}
		if m.reply != nil {
			rule.ResponseBody = m.reply.name
		}
		l.m.Methods = append(l.m.Methods, ir.Method{
			Node: l.node(m.full, m.comment, m.at, m.span, options), Parent: index,
			Input: l.typ(m.in).Ref, Output: l.typ(m.out).Ref, HTTP: []ir.HTTPRule{rule},
		})
	}
}

// template returns the path of m with the names of its fields in the braces.
func (m *method) template() string {
	var out strings.Builder
	rest := m.route
	for {
		fixed, after, ok := strings.Cut(rest, "{")
		name, next, closed := strings.Cut(after, "}")
		if !ok || !closed {
			out.WriteString(rest)
			return out.String()
		}
		if f := m.path[name]; f != nil {
			name = f.name
		}
		out.WriteString(fixed + "{" + name + "}")
		rest = next
	}
}
