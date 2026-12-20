package graphql

import "github.com/the-protobuf-project/kiln/compiler/ir"

// field stores the field f of the message d, whose name is in scope. The
// arguments that f has below the root are kept on it, and not in the module.
func (l *layout) field(d *decl, scope string, f *outField) ir.Field {
	out := ir.Field{
		Node:   l.node(scope+"."+f.name, f.comment, f.at, f.span, f.options),
		Parent: d.ref.Index, Number: f.number, Type: ir.Type{Scalar: f.scalar}, Card: f.card,
		Oneof: f.oneof, JSONName: f.json, Behavior: f.behavior,
	}
	if f.custom != nil {
		out.ScalarName = f.custom.full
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
	for _, a := range f.args {
		arg := l.field(d, out.Name, a)
		arg.SourceName = written(a.json, short(arg.Name))
		out.Arguments = append(out.Arguments, arg)
	}
	return out
}

// scalars stores the custom scalars that the file called name defines.
func (l *layout) scalars(f *ir.File, name string) {
	for _, t := range l.c.order {
		if t.form != scalarForm || t.def.span.File != name {
			continue
		}
		s := ir.CustomScalar{Node: l.node(t.full, l.c.comment(t.def.desc, nil, nil), t.def.name.span, t.def.span, nil)}
		s.SourceName = written(t.name, short(t.full))
		if u := find(t.directives, "specifiedBy"); u != nil && u.arg("url") != nil {
			s.SpecifiedBy = u.arg("url").text
		}
		f.Scalars = append(f.Scalars, s)
	}
}
