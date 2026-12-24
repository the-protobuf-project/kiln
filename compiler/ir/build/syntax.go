package build

import (
	"strings"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// syntax sets how f is written, and its edition.
func syntax(f *ir.File, fd protoreflect.FileDescriptor) {
	f.JSONFormat = jsonFormat(fd)
	switch fd.Syntax() {
	case protoreflect.Proto2:
		f.Syntax = "proto2"
	case protoreflect.Proto3:
		f.Syntax = "proto3"
	case protoreflect.Editions:
		f.Syntax = "editions"
		// EDITION_2023 is number 1000, but its name has the year.
		if e, ok := fd.(interface{ Edition() int32 }); ok {
			f.Edition = strings.TrimPrefix(descriptorpb.Edition(e.Edition()).String(), "EDITION_")
		}
	}
}

// optionImports returns the files fd imports only for their options. Go's
// descriptors have them, but protoreflect.FileDescriptor has no method for it.
func optionImports(fd protoreflect.FileDescriptor) protoreflect.FileImports {
	if f, ok := fd.(interface {
		OptionImports() protoreflect.FileImports
	}); ok {
		return f.OptionImports()
	}
	return noImports
}

// noImports is an empty list of imports.
var noImports = descriptorpb.File_google_protobuf_descriptor_proto.Imports()

// imported calls each with every file fd imports, in either way.
func imported(fd protoreflect.FileDescriptor, each func(protoreflect.FileDescriptor)) {
	for _, list := range []protoreflect.FileImports{fd.Imports(), optionImports(fd)} {
		for i := range list.Len() {
			each(list.Get(i).FileDescriptor)
		}
	}
}

// local reports whether other files cannot use d, a message or an enum.
func local(d protoreflect.Descriptor) bool {
	if v, ok := d.(interface{ Visibility() int32 }); ok {
		switch descriptorpb.SymbolVisibility(v.Visibility()) {
		case descriptorpb.SymbolVisibility_VISIBILITY_LOCAL:
			return true
		case descriptorpb.SymbolVisibility_VISIBILITY_EXPORT:
			return false
		}
	}
	_, top := d.Parent().(protoreflect.FileDescriptor)
	file := d.ParentFile()
	opts, _ := file.Options().(*descriptorpb.FileOptions)
	switch opts.GetFeatures().GetDefaultSymbolVisibility() {
	case descriptorpb.FeatureSet_VisibilityFeature_EXPORT_ALL:
		return false
	case descriptorpb.FeatureSet_VisibilityFeature_EXPORT_TOP_LEVEL:
		return !top
	case descriptorpb.FeatureSet_VisibilityFeature_LOCAL_ALL, descriptorpb.FeatureSet_VisibilityFeature_STRICT:
		return true
	}
	e, ok := file.(interface{ Edition() int32 })
	return ok && file.Syntax() == protoreflect.Editions && e.Edition() >= int32(descriptorpb.Edition_EDITION_2024) && !top
}

// encoding returns how fd is written on the wire. The descriptor has
// already worked out what its syntax, or the features of its edition, say.
func encoding(fd protoreflect.FieldDescriptor) ir.Encoding {
	return ir.Encoding{
		Required:   fd.Cardinality() == protoreflect.Required,
		Expanded:   fd.IsList() && packable(fd.Kind()) && !fd.IsPacked(),
		Delimited:  fd.Kind() == protoreflect.GroupKind,
		Unverified: unverified(fd),
	}
}

// packable reports whether a list of kind k can be written with one tag.
func packable(k protoreflect.Kind) bool {
	switch k {
	case protoreflect.StringKind, protoreflect.BytesKind, protoreflect.MessageKind, protoreflect.GroupKind:
		return false
	}
	return true
}

// defaultOf returns the default fd sets, as a descriptor writes it, and
// whether it sets one.
func defaultOf(fd protoreflect.FieldDescriptor) (string, bool) {
	if !fd.HasDefault() {
		return "", false
	}
	return protodesc.ToFieldDescriptorProto(fd).GetDefaultValue(), true
}

// fieldNumbers returns the ranges of rs. A descriptor holds the number after
// the last one of each.
func fieldNumbers(rs protoreflect.FieldRanges) []ir.Numbers {
	var out []ir.Numbers
	for i := range rs.Len() {
		out = append(out, ir.Numbers{First: int32(rs.Get(i)[0]), Last: int32(rs.Get(i)[1]) - 1})
	}
	return out
}

// enumNumbers returns the ranges of rs, which hold the last number itself.
func enumNumbers(rs protoreflect.EnumRanges) []ir.Numbers {
	var out []ir.Numbers
	for i := range rs.Len() {
		out = append(out, ir.Numbers{First: int32(rs.Get(i)[0]), Last: int32(rs.Get(i)[1])})
	}
	return out
}

// names returns list as strings.
func names(list protoreflect.Names) []string {
	var out []string
	for i := range list.Len() {
		out = append(out, string(list.Get(i)))
	}
	return out
}

// extensionList builds xds, declared in scope, and returns their indexes.
func (b *builder) extensionList(file ir.FileID, xds protoreflect.ExtensionDescriptors, scope ir.Ref) []uint32 {
	list := b.takeU32(xds.Len())
	for i := range xds.Len() {
		fd := xds.Get(i)
		idx := b.nExt
		b.nExt++
		list = append(list, idx)
		x := &b.m.Extensions[idx]
		x.Scope = scope
		b.fieldInto(&x.Field, file, fd)
		x.Parent = b.messageRef(x.Name, "extended message", fd.ContainingMessage()).Index
		b.options(&x.Node, fd.Options(), ownExtension, idx)
	}
	return list
}
