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
	msg.Local, msg.JSONFormat = ln.has("local"), ln.value("json")
	for _, k := range ln.kids {
		if k.key == "oneof" {
			o := ir.Oneof{Node: ir.Node{Name: b.arg(k, 0)}, Synthetic: len(k.args) == 2 && k.args[1] == "synthetic"}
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
		case "extension":
			n := b.extension(k, file, self)
			b.m.Messages[idx].Extensions = append(b.m.Messages[idx].Extensions, n)
		case "extensions":
			b.m.Messages[idx].Extendable = append(b.m.Messages[idx].Extendable, b.numbers(k))
		default:
			if msg := &b.m.Messages[idx]; !b.common(&msg.Node, k) && !b.reserved(&msg.Reserved, k) {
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
	b.typ(ln, &f, b.arg(ln, 2), ir.Ref{Kind: ir.KindField, Index: idx})
	b.pairs(ln, 3, func(key, v string) bool {
		if key != "oneof" {
			return b.fieldPair(&f, key, v)
		}
		for i, o := range msg.Oneofs {
			if o.Name == v {
				f.Oneof = uint32(i) + 1
			}
		}
		return f.Oneof != 0
	})
	for _, k := range ln.kids {
		if !b.common(&f.Node, k) {
			b.unknown(k, "field")
		}
	}
	b.m.Fields = append(b.m.Fields, f)
}

// fieldPair sets what one key=value argument of a field or an extension
// says, and reports whether it is one that both have.
func (b *builder) fieldPair(f *ir.Field, key, v string) (ok bool) {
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
	case "json":
		f.JSONName = v
	case "wire":
		f.Encoding, ok = encodingOf(v)
		return ok
	case "default":
		f.Default, f.HasDefault = v, true
	case "behavior":
		return b.behavior(f, v)
	case "ref":
		f.Reference.Type = v
	case "child_ref":
		f.Reference.ChildType = v
	default:
		return false
	}
	return true
}

// typ reads a type word into f, the node at at. A message or enum name is queued for
// resolving.
func (b *builder) typ(ln *line, f *ir.Field, word string, at ir.Ref) {
	if rest, ok := strings.CutPrefix(word, "map<"); ok && strings.HasSuffix(rest, ">") {
		key, value, _ := strings.Cut(strings.TrimSuffix(rest, ">"), ",")
		f.Card, f.MapKey, word = ir.Map, scalars[key], value
		if f.MapKey == ir.ScalarInvalid {
			b.errf(ln, "%q is not a map key type", key)
		}
	}
	if name, ok := strings.CutPrefix(word, "."); ok {
		b.types = append(b.types, pending{at.Index, name, ln, at.Kind})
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
		one := ir.BehaviorOf(want)
		if one == 0 {
			return false
		}
		f.Behavior |= one
	}
	return true
}

// enum builds one enum and its values and returns its index.
func (b *builder) enum(ln *line, file int, parent ir.Ref) uint32 {
	idx := uint32(len(b.m.Enums))
	e := ir.Enum{Node: ir.Node{Name: b.arg(ln, 0), File: ir.FileID(file)}, Parent: parent}
	e.Closed, e.Local, e.JSONFormat = ln.has("closed"), ln.has("local"), ln.value("json")
	e.Values.Start = uint32(len(b.m.EnumValues))
	// A value is scoped beside its enum, not inside it.
	scope := e.Name[:max(strings.LastIndex(e.Name, "."), 0)]
	for _, k := range ln.kids {
		if k.key != "value" {
			if !b.common(&e.Node, k) && !b.reserved(&e.Reserved, k) {
				b.unknown(k, "enum")
			}
			continue
		}
		v := ir.EnumValue{Node: ir.Node{Name: join(scope, b.arg(k, 0)), File: ir.FileID(file)}, Parent: idx, Number: b.number(k, 1)}
		b.pairs(k, 2, func(key, json string) bool {
			v.HasJSONName, v.JSONName = true, json
			return key == "json"
		})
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
