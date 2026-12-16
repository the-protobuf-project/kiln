package text

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// message builds one message and returns its index. Its fields are stored
// first so they sit next to each other; nested declarations follow.
func (b *builder) message(ln *line, file int, parent ir.Ref) uint32 {
	idx := uint32(len(b.m.Messages))
	msg := ir.Message{Node: ir.Node{Name: b.arg(ln, 0), File: ir.FileID(file)}, Parent: parent}
	for _, k := range ln.kids {
		if k.key == "oneof" {
			o := ir.Oneof{Name: b.arg(k, 0), Synthetic: len(k.args) == 2 && k.args[1] == "synthetic"}
			msg.Oneofs = append(msg.Oneofs, o)
		}
	}
	msg.Fields.Start = uint32(len(b.m.Fields))
	for _, k := range ln.kids {
		if k.key == "field" {
			b.field(k, file, idx, &msg)
			msg.Fields.Len++
		}
	}
	b.m.Messages = append(b.m.Messages, msg)
	self := ir.Ref{Kind: ir.KindMessage, Index: idx}
	for _, k := range ln.kids {
		switch k.key {
		case "oneof", "field":
		case "resource":
			r := b.resource(k, file, self)
			b.m.Messages[idx].Resource = ir.Ref{Kind: ir.KindResource, Index: r}
		case "message":
			n := b.message(k, file, self)
			b.m.Messages[idx].Nested = append(b.m.Messages[idx].Nested, n)
		case "enum":
			n := b.enum(k, file, self)
			b.m.Messages[idx].Enums = append(b.m.Messages[idx].Enums, n)
		default:
			if !b.common(&b.m.Messages[idx].Node, k) {
				b.unknown(k, "message")
			}
		}
	}
	return idx
}

// field builds one field of msg, which will be stored at index parent.
func (b *builder) field(ln *line, file int, parent uint32, msg *ir.Message) {
	idx := uint32(len(b.m.Fields))
	f := ir.Field{Node: ir.Node{Name: join(msg.Name, b.arg(ln, 0)), File: ir.FileID(file)}, Parent: parent}
	f.Number = b.number(ln, 1)
	b.typ(ln, idx, &f, b.arg(ln, 2))
	b.pairs(ln, 3, func(key, v string) bool {
		switch key {
		case "card":
			switch v {
			case "optional":
				f.Card = ir.Optional
			case "repeated":
				f.Card = ir.Repeated
			default:
				return false
			}
		case "oneof":
			for i, o := range msg.Oneofs {
				if o.Name == v {
					f.Oneof = uint32(i) + 1
				}
			}
			return f.Oneof != 0
		case "json":
			f.JSONName = v
		case "behavior":
			return b.behavior(&f, v)
		case "ref":
			f.Reference.Type = v
		case "child_ref":
			f.Reference.ChildType = v
		default:
			return false
		}
		return true
	})
	for _, k := range ln.kids {
		if !b.common(&f.Node, k) {
			b.unknown(k, "field")
		}
	}
	b.m.Fields = append(b.m.Fields, f)
}

// typ reads a type word into f. A message or enum name is queued for
// resolving.
func (b *builder) typ(ln *line, idx uint32, f *ir.Field, word string) {
	if rest, ok := strings.CutPrefix(word, "map<"); ok && strings.HasSuffix(rest, ">") {
		key, value, _ := strings.Cut(strings.TrimSuffix(rest, ">"), ",")
		f.Card, f.MapKey, word = ir.Map, scalars[key], value
		if f.MapKey == ir.ScalarInvalid {
			b.errf(ln, "%q is not a map key type", key)
		}
	}
	if name, ok := strings.CutPrefix(word, "."); ok {
		b.types = append(b.types, pending{idx, name, ln})
		return
	}
	if f.Type.Scalar = scalars[word]; f.Type.Scalar == ir.ScalarInvalid {
		b.errf(ln, "%q is not a type; a message or enum is written with a leading dot", word)
	}
}

// behavior sets the behaviours named in list, which is comma separated,
// and reports whether every name was known.
func (b *builder) behavior(f *ir.Field, list string) bool {
	for _, want := range strings.Split(list, ",") {
		found := false
		for i, name := range behaviors {
			if name == want {
				f.Behavior |= 1 << i
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// enum builds one enum and its values and returns its index.
func (b *builder) enum(ln *line, file int, parent ir.Ref) uint32 {
	idx := uint32(len(b.m.Enums))
	e := ir.Enum{Node: ir.Node{Name: b.arg(ln, 0), File: ir.FileID(file)}, Parent: parent}
	e.Values.Start = uint32(len(b.m.EnumValues))
	// A value is scoped beside its enum, not inside it.
	scope := e.Name[:max(strings.LastIndex(e.Name, "."), 0)]
	for _, k := range ln.kids {
		if k.key != "value" {
			if !b.common(&e.Node, k) {
				b.unknown(k, "enum")
			}
			continue
		}
		v := ir.EnumValue{Node: ir.Node{Name: join(scope, b.arg(k, 0)), File: ir.FileID(file)}, Parent: idx, Number: b.number(k, 1)}
		for _, kk := range k.kids {
			if !b.common(&v.Node, kk) {
				b.unknown(kk, "value")
			}
		}
		b.m.EnumValues = append(b.m.EnumValues, v)
		e.Values.Len++
	}
	b.m.Enums = append(b.m.Enums, e)
	return idx
}

// resolve turns every queued name into a reference.
func (b *builder) resolve() {
	for _, p := range b.imports {
		r, ok := b.m.FileByPath(p.name)
		if !ok {
			b.errf(p.at, "imported file %q is not in this module", p.name)
			continue
		}
		b.m.Files[p.index].Imports = append(b.m.Files[p.index].Imports, ir.FileID(r.Index))
	}
	for _, p := range b.types {
		r, _ := b.m.Lookup(p.name)
		switch r.Kind {
		case ir.KindMessage:
			b.m.Fields[p.index].Type = ir.Type{Scalar: ir.MessageType, Ref: r}
		case ir.KindEnum:
			b.m.Fields[p.index].Type = ir.Type{Scalar: ir.EnumType, Ref: r}
		default:
			b.errf(p.at, "%q is not a message or enum of this module", p.name)
		}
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
