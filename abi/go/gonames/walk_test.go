// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// ours returns every name that New(req) gives, keyed by the kind and the
// full name of what it names.
func ours(t *testing.T, req *pluginpb.CodeGeneratorRequest) map[string]string {
	t.Helper()
	n, err := New(req)
	if err != nil {
		t.Fatal(err)
	}
	files, err := protodesc.NewFiles(&descriptorpb.FileDescriptorSet{File: req.GetProtoFile()})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	var messages func(mds protoreflect.MessageDescriptors)
	enums := func(eds protoreflect.EnumDescriptors) {
		for i := range eds.Len() {
			ed := eds.Get(i)
			out["enum "+string(ed.FullName())] = n.Enum(ed).String()
			for j := range ed.Values().Len() {
				v := ed.Values().Get(j)
				out["value "+string(ed.FullName())+"."+string(v.Name())] = strings.TrimSpace(n.EnumValue(v).String() + " " + n.EnumValueAlias(v).Name)
			}
		}
	}
	extensions := func(xds protoreflect.ExtensionDescriptors) {
		for i := range xds.Len() {
			x := xds.Get(i)
			out["extension "+string(x.FullName())] = n.Extension(x).String() + " " + n.Field(x)
		}
	}
	messages = func(mds protoreflect.MessageDescriptors) {
		for i := range mds.Len() {
			md := mds.Get(i)
			out["message "+string(md.FullName())] = n.Message(md).String()
			for j := range md.Fields().Len() {
				fd := md.Fields().Get(j)
				out["field "+string(fd.FullName())] = n.Field(fd) + " " + n.OneofWrapper(fd).String()
			}
			for j := range md.Oneofs().Len() {
				od := md.Oneofs().Get(j)
				out["oneof "+string(od.FullName())] = n.Oneof(od) + " " + n.OneofInterface(od).String()
			}
			messages(md.Messages())
			enums(md.Enums())
			extensions(md.Extensions())
		}
	}
	files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		f, ok := n.File(fd.Path())
		if !ok {
			return true
		}
		out["file "+fd.Path()] = strings.Join([]string{f.ImportPath, f.PackageName, f.FilenamePrefix, f.Descriptor.String()}, " ")
		messages(fd.Messages())
		enums(fd.Enums())
		extensions(fd.Extensions())
		for i := range fd.Services().Len() {
			sd := fd.Services().Get(i)
			out["service "+string(sd.FullName())] = n.Service(sd)
			for j := range sd.Methods().Len() {
				out["method "+string(sd.Methods().Get(j).FullName())] = n.Method(sd.Methods().Get(j))
			}
		}
		return true
	})
	return out
}

// theirs returns the same names from protogen, which protoc-gen-go uses.
// protogen has no name for the variable of an extension; that one is put
// together as protoc-gen-go does it.
func theirs(t *testing.T, req *pluginpb.CodeGeneratorRequest) map[string]string {
	t.Helper()
	gen, err := protogen.Options{}.New(req)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	var messages func(ms []*protogen.Message)
	enums := func(es []*protogen.Enum) {
		for _, e := range es {
			out["enum "+string(e.Desc.FullName())] = id(e.GoIdent)
			for _, v := range e.Values {
				out["value "+string(e.Desc.FullName())+"."+string(v.Desc.Name())] = strings.TrimSpace(id(v.GoIdent) + " " + v.PrefixedAlias.GoName)
			}
		}
	}
	extensions := func(xs []*protogen.Extension) {
		for _, x := range xs {
			name := "E_"
			if x.Parent != nil {
				name += x.Parent.GoIdent.GoName + "_"
			}
			out["extension "+string(x.Desc.FullName())] = id(x.GoIdent.GoImportPath.Ident(name+x.GoName)) + " " + x.GoName
		}
	}
	messages = func(ms []*protogen.Message) {
		for _, m := range ms {
			out["message "+string(m.Desc.FullName())] = id(m.GoIdent)
			for _, f := range m.Fields {
				out["field "+string(f.Desc.FullName())] = f.GoName + " " + id(f.GoIdent)
			}
			for _, o := range m.Oneofs {
				out["oneof "+string(o.Desc.FullName())] = o.GoName + " " + id(o.GoIdent.GoImportPath.Ident("is"+o.GoIdent.GoName))
			}
			messages(m.Messages)
			enums(m.Enums)
			extensions(m.Extensions)
		}
	}
	for _, f := range gen.Files {
		out["file "+f.Desc.Path()] = strings.Join([]string{string(f.GoImportPath), string(f.GoPackageName), f.GeneratedFilenamePrefix, id(f.GoDescriptorIdent)}, " ")
		messages(f.Messages)
		enums(f.Enums)
		extensions(f.Extensions)
		for _, s := range f.Services {
			out["service "+string(s.Desc.FullName())] = s.GoName
			for _, m := range s.Methods {
				out["method "+string(m.Desc.FullName())] = m.GoName
			}
		}
	}
	return out
}

// id writes a name of protogen as Ident.String does.
func id(g protogen.GoIdent) string {
	return Ident{ImportPath: string(g.GoImportPath), Name: g.GoName}.String()
}
