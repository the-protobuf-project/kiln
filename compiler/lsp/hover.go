package lsp

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// hover answers textDocument/hover: what the name under the cursor declares,
// its comment and its facts.
func hover(v *view, p documentParams) any {
	r, start, end, ok := v.target(v.offset(p.Position))
	if !ok {
		return nil
	}
	h := Hover{Range: Range{v.at.position(start), v.at.position(end)}}
	h.Contents.Kind = "markdown"
	h.Contents.Value = v.describe(r)
	return h
}

// definition answers textDocument/definition: where the name under the cursor
// is declared.
func definition(v *view, p documentParams) any {
	r, _, _, ok := v.target(v.offset(p.Position))
	if !ok {
		return nil
	}
	if at, ok := v.place(r); ok {
		return at
	}
	return nil
}

// describe returns the node r in Markdown: what it is, its comment, and every
// fact that applies to it with where the answer came from.
func (v *view) describe(r ir.Ref) string {
	n := v.m.Node(r)
	var out strings.Builder
	fmt.Fprintf(&out, "```proto\n%s\n```\n", v.headline(r))
	if c := strings.TrimSpace(n.Comment); c != "" {
		fmt.Fprintf(&out, "\n%s\n", c)
	}
	t := v.b.res.Facts
	v.b.facts.Lock() // a table answers one question at a time
	defer v.b.facts.Unlock()
	first := true
	for _, id := range t.Keys() {
		if kind, _ := t.Kind(id); kind != ir.KindInvalid && kind != r.Kind {
			continue
		}
		info, ok := t.Explain(id, r)
		if !ok || info.Source == fact.Unset {
			continue
		}
		if first {
			out.WriteString("\n**Facts**\n\n")
			first = false
		}
		fmt.Fprintf(&out, "- `%s`: %s %s\n", id, value(t.Format(info.Value), n.Comment), from(info))
	}
	return out.String()
}

// value returns the value of a fact as Markdown. What spans lines is shown
// only by its first, or as "the comment" when it is that.
func value(v, comment string) string {
	switch {
	case v == "":
		return "none"
	case v == strings.TrimSpace(comment) && strings.Contains(v, "\n"):
		return "the comment"
	}
	if first, _, cut := strings.Cut(v, "\n"); cut {
		v = first + " …"
	}
	if strings.Contains(v, "`") {
		return "`` " + v + " ``"
	}
	return "`" + v + "`"
}

// from says in words where the answer to a fact came from.
func from(info fact.Info) string {
	s := "*" + info.Source.String()
	if info.Rule != "" {
		s += " by " + info.Rule
	}
	if info.Span.IsValid() {
		s += fmt.Sprintf(" at %s line %d", info.Span.File, info.Span.Start.Line)
	}
	if info.Redundant {
		s += ", which is derived anyway"
	}
	return s + "*"
}

// headline returns r as it could be declared, with its full name.
func (v *view) headline(r ir.Ref) string {
	m := v.m
	name := m.Node(r).Name
	switch r.Kind {
	case ir.KindField:
		f := &m.Fields[r.Index]
		typ := v.typeName(f.Type)
		switch f.Card {
		case ir.Repeated:
			typ = "repeated " + typ
		case ir.Map:
			typ = "map<" + f.MapKey.String() + ", " + typ + ">"
		}
		return fmt.Sprintf("%s %s = %d", typ, name, f.Number)
	case ir.KindExtension:
		return "extend " + name
	case ir.KindEnumValue:
		return fmt.Sprintf("%s = %d", name, m.EnumValues[r.Index].Number)
	case ir.KindMethod:
		x := &m.Methods[r.Index]
		return fmt.Sprintf("rpc %s(%s%s) returns (%s%s)", name, stream(x.ClientStreaming),
			v.typeName(ir.Type{Ref: x.Input}), stream(x.ServerStreaming), v.typeName(ir.Type{Ref: x.Output}))
	case ir.KindService:
		return "service " + name
	case ir.KindResource:
		return "resource " + strings.Join(append([]string{name}, m.Resources[r.Index].Patterns...), "\n  ")
	case ir.KindFile:
		return "import \"" + name + "\""
	}
	return r.Kind.String() + " " + name
}

// typeName returns the type of a field's value as a proto writes it.
func (v *view) typeName(t ir.Type) string {
	if n := v.m.Node(t.Ref); n != nil {
		return n.Name
	}
	return t.Scalar.String()
}

// stream returns "stream " for a side that streams.
func stream(on bool) string {
	if on {
		return "stream "
	}
	return ""
}
