package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// typeOf returns the type of the values of fd, which is the field named
// name or the value half of its map entry.
func (b *builder) typeOf(name string, fd protoreflect.FieldDescriptor) ir.Type {
	t := ir.Type{Scalar: scalarOf(fd.Kind())}
	switch t.Scalar {
	case ir.MessageType:
		t.Ref = b.messageRef(name, "type", fd.Message())
	case ir.EnumType:
		ed := fd.Enum()
		if ed == nil {
			b.errorf(CodeUnresolved, "field %s has no enum type", name)
			break
		}
		idx, ok := b.enums[ed.FullName()]
		if !ok {
			b.errorf(CodeUnresolved, "type %s of field %s is not in the module", ed.FullName(), name)
			break
		}
		t.Ref = ir.Ref{Kind: ir.KindEnum, Index: idx}
	}
	return t
}

// messageRef returns the Ref of md, which is the type, request or
// response (what) of the node named name. A message that is not in the
// module is reported and gives the zero Ref.
func (b *builder) messageRef(name, what string, md protoreflect.MessageDescriptor) ir.Ref {
	if md == nil {
		b.errorf(CodeUnresolved, "%s has no %s", name, what)
		return ir.Ref{}
	}
	idx, ok := b.msgs[md.FullName()]
	if !ok {
		b.errorf(CodeUnresolved, "%s %s of %s is not in the module", what, md.FullName(), name)
		return ir.Ref{}
	}
	return ir.Ref{Kind: ir.KindMessage, Index: idx}
}

// scalarOf maps a descriptor kind to its scalar. A group is a message.
func scalarOf(k protoreflect.Kind) ir.Scalar {
	switch k {
	case protoreflect.DoubleKind:
		return ir.Double
	case protoreflect.FloatKind:
		return ir.Float
	case protoreflect.Int32Kind:
		return ir.Int32
	case protoreflect.Int64Kind:
		return ir.Int64
	case protoreflect.Uint32Kind:
		return ir.Uint32
	case protoreflect.Uint64Kind:
		return ir.Uint64
	case protoreflect.Sint32Kind:
		return ir.Sint32
	case protoreflect.Sint64Kind:
		return ir.Sint64
	case protoreflect.Fixed32Kind:
		return ir.Fixed32
	case protoreflect.Fixed64Kind:
		return ir.Fixed64
	case protoreflect.Sfixed32Kind:
		return ir.Sfixed32
	case protoreflect.Sfixed64Kind:
		return ir.Sfixed64
	case protoreflect.BoolKind:
		return ir.Bool
	case protoreflect.StringKind:
		return ir.String
	case protoreflect.BytesKind:
		return ir.Bytes
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return ir.MessageType
	case protoreflect.EnumKind:
		return ir.EnumType
	}
	return ir.ScalarInvalid
}
