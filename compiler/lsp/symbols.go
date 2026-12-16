package lsp

import (
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// The kinds of symbol of the protocol that the server uses.
const (
	symbolMethod     = 6
	symbolField      = 8
	symbolEnum       = 10
	symbolInterface  = 11
	symbolObject     = 19
	symbolEnumMember = 22
	symbolStruct     = 23
)

// symbols answers textDocument/documentSymbol: the declarations of the
// document, with what is declared in them.
func symbols(v *view, _ documentParams) any {
	m := v.m
	if m == nil {
		return nil
	}
	f := &m.Files[v.file]
	out := []Symbol{}
	add := func(k ir.Kind, list []uint32) {
		for _, i := range list {
			if s, ok := v.symbol(ir.Ref{Kind: k, Index: i}); ok {
				out = append(out, s)
			}
		}
	}
	add(ir.KindMessage, f.Messages)
	add(ir.KindEnum, f.Enums)
	add(ir.KindService, f.Services)
	add(ir.KindExtension, f.Extensions)
	for _, i := range f.Resources {
		if m.Resources[i].Message.IsZero() { // the others are in their message
			add(ir.KindResource, []uint32{i})
		}
	}
	return out
}

// symbol returns the node r with what is declared in it. ok is false when it
// is nowhere in the document.
func (v *view) symbol(r ir.Ref) (s Symbol, ok bool) {
	m := v.m
	n := m.Node(r)
	if n.Span.File != v.name || !n.Span.IsValid() {
		return Symbol{}, false
	}
	s = Symbol{Name: n.Short(), Detail: v.headline(r), Range: v.at.span(n.Span)}
	s.Selection = s.Range
	if n.NameSpan.IsValid() && n.Span.Contains(n.NameSpan) {
		s.Selection = v.at.span(n.NameSpan)
	}
	var kids []ir.Ref
	each := func(k ir.Kind, list []uint32) {
		for _, i := range list {
			kids = append(kids, ir.Ref{Kind: k, Index: i})
		}
	}
	span := func(k ir.Kind, r ir.Range) {
		for i := range r.Len {
			kids = append(kids, ir.Ref{Kind: k, Index: r.At(int(i))})
		}
	}
	switch r.Kind {
	case ir.KindMessage:
		s.Kind = symbolStruct
		x := &m.Messages[r.Index]
		span(ir.KindField, x.Fields)
		each(ir.KindMessage, x.Nested)
		each(ir.KindEnum, x.Enums)
		each(ir.KindExtension, x.Extensions)
	case ir.KindEnum:
		s.Kind = symbolEnum
		span(ir.KindEnumValue, m.Enums[r.Index].Values)
	case ir.KindService:
		s.Kind = symbolInterface
		span(ir.KindMethod, m.Services[r.Index].Methods)
	case ir.KindMethod:
		s.Kind = symbolMethod
	case ir.KindEnumValue:
		s.Kind = symbolEnumMember
	case ir.KindResource:
		s.Kind, s.Name = symbolObject, n.Name
	default:
		s.Kind = symbolField
	}
	for _, k := range kids {
		if c, ok := v.symbol(k); ok {
			s.Children = append(s.Children, c)
		}
	}
	return s, true
}
