// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/gofeaturespb"
)

// Message returns the Go type of a message. A nested message has the names
// around it before its own: "Book_Chapter".
func (n *Names) Message(md protoreflect.MessageDescriptor) Ident { return n.typ(md) }

// Enum returns the Go type of an enum, named as a message is.
func (n *Names) Enum(ed protoreflect.EnumDescriptor) Ident { return n.typ(ed) }

// typ names a message or an enum by its name below its package.
func (n *Names) typ(d protoreflect.Descriptor) Ident {
	name := strings.TrimPrefix(string(d.FullName()), string(d.ParentFile().Package())+".")
	return n.ident(d, CamelCase(name))
}

// EnumValue returns the Go constant of an enum value. It starts with the
// type of the message around its enum, or else of its enum, and the value's
// name follows as it is written: "Color_COLOR_RED", "Book_HARDCOVER". With
// features.(pb.go).strip_enum_prefix the enum's name is taken off the
// value's: "Color_RED".
func (n *Names) EnumValue(vd protoreflect.EnumValueDescriptor) Ident {
	short, _ := n.enumValue(vd)
	return short
}

// EnumValueAlias returns the constant that protoc-gen-go also writes for an
// enum value under strip_enum_prefix = STRIP_ENUM_PREFIX_GENERATE_BOTH: the
// name with the enum's name still in it. It is the zero Ident otherwise.
func (n *Names) EnumValueAlias(vd protoreflect.EnumValueDescriptor) Ident {
	_, long := n.enumValue(vd)
	return long
}

func (n *Names) enumValue(vd protoreflect.EnumValueDescriptor) (name, alias Ident) {
	ed, _ := vd.Parent().(protoreflect.EnumDescriptor)
	before := n.typ(ed).Name + "_"
	if md, ok := ed.Parent().(protoreflect.MessageDescriptor); ok {
		before = n.typ(md).Name + "_"
	}
	long := before + string(vd.Name())
	short := before + trimEnumPrefix(string(vd.Name()), strings.ReplaceAll(strings.ToLower(string(ed.Name())), "_", ""))
	switch stripEnumPrefix(vd) {
	case gofeaturespb.GoFeatures_STRIP_ENUM_PREFIX_STRIP:
		return n.ident(vd, short), Ident{}
	case gofeaturespb.GoFeatures_STRIP_ENUM_PREFIX_GENERATE_BOTH:
		return n.ident(vd, short), n.ident(vd, long)
	}
	return n.ident(vd, long), Ident{}
}

// stripEnumPrefix returns features.(pb.go).strip_enum_prefix as it holds
// for vd: what the value says, or else its enum, or else what is around
// that, up to the file. Nothing set means keep.
func stripEnumPrefix(vd protoreflect.EnumValueDescriptor) gofeaturespb.GoFeatures_StripEnumPrefix {
	for d := protoreflect.Descriptor(vd); d != nil; d = d.Parent() {
		var fs *descriptorpb.FeatureSet
		switch o := d.Options().(type) {
		case *descriptorpb.EnumValueOptions:
			fs = o.GetFeatures()
		case *descriptorpb.EnumOptions:
			fs = o.GetFeatures()
		case *descriptorpb.MessageOptions:
			fs = o.GetFeatures()
		case *descriptorpb.FileOptions:
			fs = o.GetFeatures()
		}
		if fs == nil || !proto.HasExtension(fs, gofeaturespb.E_Go) {
			continue
		}
		if gf, _ := proto.GetExtension(fs, gofeaturespb.E_Go).(*gofeaturespb.GoFeatures); gf.GetStripEnumPrefix() != gofeaturespb.GoFeatures_STRIP_ENUM_PREFIX_UNSPECIFIED {
			return gf.GetStripEnumPrefix()
		}
	}
	return gofeaturespb.GoFeatures_STRIP_ENUM_PREFIX_KEEP
}

// Extension returns the Go variable of an extension: "E_Hint", or
// "E_Book_Hint" for one that is declared inside the message Book.
func (n *Names) Extension(xd protoreflect.FieldDescriptor) Ident {
	name := "E_"
	if md, ok := xd.Parent().(protoreflect.MessageDescriptor); ok {
		name += n.typ(md).Name + "_"
	}
	return n.ident(xd, name+CamelCase(string(xd.Name())))
}

// Service returns the Go name of a service, which protoc-gen-go-grpc and
// others build their names on: "LibraryService".
func (n *Names) Service(sd protoreflect.ServiceDescriptor) string {
	return CamelCase(string(sd.Name()))
}

// Method returns the Go name of a method: "GetBook".
func (n *Names) Method(md protoreflect.MethodDescriptor) string {
	return CamelCase(string(md.Name()))
}
