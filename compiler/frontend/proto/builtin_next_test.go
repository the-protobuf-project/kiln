package proto

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// TestBuiltinCommentsNextCompiler checks that the second compiler, which reads
// the built-in files as printed text, gives each declaration of them the
// comment that the first one does.
func TestBuiltinCommentsNextCompiler(t *testing.T) {
	res, diags, err := run(t, Options{
		Inputs:          []string{"builtincomments/acme"},
		ImportPaths:     []string{"builtincomments"},
		BuiltinComments: true,
	})
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	checked := 0
	imports := res.Files[0].Imports()
	for i := range imports.Len() {
		file := imports.Get(i).FileDescriptor
		if !inBuiltinTree(file.Path()) {
			continue
		}
		linked, err := protoregistry.GlobalFiles.FindFileByPath(file.Path())
		if err != nil {
			t.Fatal(err)
		}
		want := commented(linked)
		walkDescs(file, func(d protoreflect.Descriptor) {
			p, ok := pathOf(d)
			if !ok {
				return
			}
			other, err := protoregistry.GlobalFiles.FindDescriptorByName(d.FullName())
			if err != nil {
				t.Errorf("%s: %v", d.FullName(), err)
				return
			}
			got, exp := file.SourceLocations().ByPath(p), want.SourceLocations().ByDescriptor(other)
			if got.LeadingComments != exp.LeadingComments || exp.LeadingComments == "" && len(exp.Path) == 0 && got.LeadingComments != "" {
				t.Errorf("%s: comment %q, the first compiler has %q", d.FullName(), got.LeadingComments, exp.LeadingComments)
			}
			checked++
		})
	}
	if checked < 100 {
		t.Errorf("only %d declarations compared", checked)
	}
}

// walkDescs calls do for every message, field, enum, value, service and method
// of f.
func walkDescs(f protoreflect.FileDescriptor, do func(protoreflect.Descriptor)) {
	var message func(m protoreflect.MessageDescriptor)
	enum := func(e protoreflect.EnumDescriptor) {
		do(e)
		for i := range e.Values().Len() {
			do(e.Values().Get(i))
		}
	}
	message = func(m protoreflect.MessageDescriptor) {
		do(m)
		for i := range m.Fields().Len() {
			do(m.Fields().Get(i))
		}
		for i := range m.Messages().Len() {
			message(m.Messages().Get(i))
		}
		for i := range m.Enums().Len() {
			enum(m.Enums().Get(i))
		}
	}
	for i := range f.Messages().Len() {
		message(f.Messages().Get(i))
	}
	for i := range f.Enums().Len() {
		enum(f.Enums().Get(i))
	}
	for i := range f.Services().Len() {
		s := f.Services().Get(i)
		do(s)
		for j := range s.Methods().Len() {
			do(s.Methods().Get(j))
		}
	}
}
