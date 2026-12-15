package build

import (
	"math"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// encode writes a message-typed option value in wire format. Deterministic
// matters: without it the fields of a dynamic message are written in map
// order, and the bytes of an option would change from run to run.
var encode = proto.MarshalOptions{AllowPartial: true, Deterministic: true}

// value is the callback of protoreflect.Message.Range over an options
// message: it gets each option the message has a type for. It encodes the
// value, or each element of a repeated one, and hands it to record.
//
// Encoding field by field, and not the whole message at once, is what
// keeps the builder fast: the Go runtime builds a new encoder for a
// dynamic extension every time it marshals one.
func (b *builder) value(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
	switch {
	case fd.IsMap():
		// No options message has a map, and an extension cannot be one.
		b.errorf(CodeOption, "option %s of %s is a map, which the IR cannot hold", fd.FullName(), b.cur.n.Name)
	case fd.IsList():
		list := v.List()
		for i := range list.Len() {
			b.element(fd, list.Get(i))
		}
	default:
		b.element(fd, v)
	}
	return true
}

// element encodes one value of option fd and hands it to record.
func (b *builder) element(fd protoreflect.FieldDescriptor, v protoreflect.Value) {
	buf, typ := b.scratch[:0], protowire.VarintType
	switch fd.Kind() {
	case protoreflect.BoolKind:
		buf = protowire.AppendVarint(buf, protowire.EncodeBool(v.Bool()))
	case protoreflect.EnumKind:
		buf = protowire.AppendVarint(buf, uint64(int64(v.Enum())))
	case protoreflect.Int32Kind, protoreflect.Int64Kind:
		buf = protowire.AppendVarint(buf, uint64(v.Int()))
	case protoreflect.Sint32Kind, protoreflect.Sint64Kind:
		buf = protowire.AppendVarint(buf, protowire.EncodeZigZag(v.Int()))
	case protoreflect.Uint32Kind, protoreflect.Uint64Kind:
		buf = protowire.AppendVarint(buf, v.Uint())
	case protoreflect.Fixed32Kind:
		buf, typ = protowire.AppendFixed32(buf, uint32(v.Uint())), protowire.Fixed32Type
	case protoreflect.Sfixed32Kind:
		buf, typ = protowire.AppendFixed32(buf, uint32(v.Int())), protowire.Fixed32Type
	case protoreflect.FloatKind:
		buf, typ = protowire.AppendFixed32(buf, math.Float32bits(float32(v.Float()))), protowire.Fixed32Type
	case protoreflect.Fixed64Kind:
		buf, typ = protowire.AppendFixed64(buf, v.Uint()), protowire.Fixed64Type
	case protoreflect.Sfixed64Kind:
		buf, typ = protowire.AppendFixed64(buf, uint64(v.Int())), protowire.Fixed64Type
	case protoreflect.DoubleKind:
		buf, typ = protowire.AppendFixed64(buf, math.Float64bits(v.Float())), protowire.Fixed64Type
	case protoreflect.StringKind:
		buf, typ = append(buf, v.String()...), protowire.BytesType
	case protoreflect.BytesKind:
		buf, typ = append(buf, v.Bytes()...), protowire.BytesType
	case protoreflect.MessageKind, protoreflect.GroupKind:
		// A group is stored like a message: its fields, with no end tag.
		out, err := encode.MarshalAppend(buf, v.Message().Interface())
		if err != nil {
			b.errorf(CodeOption, "option %s of %s cannot be encoded: %v", fd.FullName(), b.cur.n.Name, err)
			return
		}
		buf, typ = out, protowire.BytesType
	default:
		b.errorf(CodeOption, "option %s of %s has a type the builder does not know", fd.FullName(), b.cur.n.Name)
		return
	}
	b.scratch = buf
	w := wire{num: fd.Number(), typ: typ, val: buf}
	b.record(&w, fd)
}
