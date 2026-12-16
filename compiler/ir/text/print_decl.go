package text

import (
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// message writes one message: its resource, oneofs and fields, then the
// messages and enums nested in it.
func (p *printer) message(depth int, i uint32) {
	if !p.m.Has(ir.Ref{Kind: ir.KindMessage, Index: i}) {
		return
	}
	msg := &p.m.Messages[i]
	p.line(depth, "message", atom(msg.Name), word("local", msg.Local))
	p.node(depth+1, &msg.Node)
	if p.m.Has(msg.Resource) && msg.Resource.Kind == ir.KindResource {
		p.resource(depth+1, &p.m.Resources[msg.Resource.Index])
	}
	p.numbers(depth+1, "extensions", msg.Extendable)
	p.reserved(depth+1, &msg.Reserved)
	for _, o := range msg.Oneofs {
		synthetic := ""
		if o.Synthetic {
			synthetic = "synthetic"
		}
		p.line(depth+1, "oneof", atom(o.Name), synthetic)
	}
	for j := range int(msg.Fields.Len) {
		if at := msg.Fields.At(j); int(at) < len(p.m.Fields) {
			p.field(depth+1, msg, &p.m.Fields[at])
		}
	}
	for _, n := range msg.Nested {
		p.message(depth+1, n)
	}
	for _, e := range msg.Enums {
		p.enum(depth+1, e)
	}
	p.extensions(depth+1, msg.Extensions)
}

// field writes one field on one line, then its comment and options.
func (p *printer) field(depth int, msg *ir.Message, f *ir.Field) {
	oneof := ""
	if f.Oneof > 0 && int(f.Oneof) <= len(msg.Oneofs) {
		oneof = msg.Oneofs[f.Oneof-1].Name
	}
	p.line(depth, append([]string{"field", atom(f.Short())}, p.fieldWords(f, kv("oneof", oneof))...)...)
	p.node(depth+1, &f.Node)
}

// fieldWords returns the arguments of a field or an extension after its
// name. place says where it belongs, and is written after its cardinality.
func (p *printer) fieldWords(f *ir.Field, place string) []string {
	card := ""
	if f.Card == ir.Optional || f.Card == ir.Repeated {
		card = f.Card.String()
	}
	return []string{
		strconv.Itoa(int(f.Number)), p.typ(f), kv("card", card), place, kv("json", f.JSONName),
		kv("wire", encodingText(f.Encoding)), defaultText(f),
		kv("behavior", behaviorText(f.Behavior)),
		kv("ref", f.Reference.Type), kv("child_ref", f.Reference.ChildType),
	}
}

// typ returns the type of f as one word: a proto keyword, a dotted name
// for a message or enum, or map<key,value>.
func (p *printer) typ(f *ir.Field) string {
	t := f.Type.Scalar.String()
	if f.Type.Scalar == ir.MessageType || f.Type.Scalar == ir.EnumType {
		t = "." + p.name(f.Type.Ref)
	}
	if f.Card == ir.Map {
		return "map<" + f.MapKey.String() + "," + t + ">"
	}
	return t
}

// behaviorText returns the names of the bits set in b, joined by commas.
func behaviorText(b ir.Behavior) string {
	var names []string
	for i, name := range behaviors {
		if b&(1<<i) != 0 {
			names = append(names, name)
		}
	}
	return strings.Join(names, ",")
}

// enum writes one enum and its values.
func (p *printer) enum(depth int, i uint32) {
	if !p.m.Has(ir.Ref{Kind: ir.KindEnum, Index: i}) {
		return
	}
	e := &p.m.Enums[i]
	p.line(depth, "enum", atom(e.Name), word("closed", e.Closed), word("local", e.Local))
	p.node(depth+1, &e.Node)
	p.reserved(depth+1, &e.Reserved)
	for j := range int(e.Values.Len) {
		at := e.Values.At(j)
		if int(at) >= len(p.m.EnumValues) {
			continue
		}
		v := &p.m.EnumValues[at]
		p.line(depth+1, "value", atom(v.Short()), strconv.Itoa(int(v.Number)))
		p.node(depth+2, &v.Node)
	}
}
