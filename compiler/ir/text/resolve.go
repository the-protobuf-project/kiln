package text

import "github.com/the-protobuf-project/kiln/compiler/ir"

// resolve turns every queued name into a reference.
func (b *builder) resolve() {
	for _, p := range b.imports {
		r, ok := b.m.FileByPath(p.name)
		if !ok {
			b.errf(p.at, "imported file %q is not in this module", p.name)
			continue
		}
		f := &b.m.Files[p.index]
		if p.at.has("option") {
			f.OptionImports = append(f.OptionImports, ir.FileID(r.Index))
			continue
		}
		f.Imports = append(f.Imports, ir.FileID(r.Index))
		if p.at.has("public") {
			f.Public = append(f.Public, ir.FileID(r.Index))
		}
	}
	for _, p := range b.types {
		var f *ir.Field
		if p.kind == ir.KindExtension {
			f = &b.m.Extensions[p.index].Field
		} else {
			f = &b.m.Fields[p.index]
		}
		r, _ := b.m.Lookup(p.name)
		switch r.Kind {
		case ir.KindMessage:
			f.Type = ir.Type{Scalar: ir.MessageType, Ref: r}
		case ir.KindEnum:
			f.Type = ir.Type{Scalar: ir.EnumType, Ref: r}
		default:
			b.errf(p.at, "%q is not a message or enum of this module", p.name)
		}
	}
	for _, p := range b.extends {
		b.m.Extensions[p.index].Parent = b.messageRef(p).Index
	}
	for _, p := range b.inputs {
		b.m.Methods[p.index].Input = b.messageRef(p)
	}
	for _, p := range b.outputs {
		b.m.Methods[p.index].Output = b.messageRef(p)
	}
}

// messageRef resolves p to a message.
func (b *builder) messageRef(p pending) ir.Ref {
	r, _ := b.m.Lookup(p.name)
	if r.Kind != ir.KindMessage {
		b.errf(p.at, "%q is not a message of this module", p.name)
	}
	return r
}
