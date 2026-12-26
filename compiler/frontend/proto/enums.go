package proto

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// checkOpenEnums reports each field of a proto3 message whose type is a
// closed enum, such as one of proto2, as protoc does: a proto3 message
// reads an unknown value of an enum into the field, which a closed enum
// cannot hold. protocompile does not check it.
func checkOpenEnums(files []protoreflect.FileDescriptor, rep *report) {
	for _, fd := range files {
		if fd.Syntax() == protoreflect.Proto3 {
			checkMessages(fd.Messages(), rep)
		}
	}
}

func checkMessages(mds protoreflect.MessageDescriptors, rep *report) {
	for i := range mds.Len() {
		md := mds.Get(i)
		fields := md.Fields()
		for j := range fields.Len() {
			f := fields.Get(j)
			if f.IsMap() {
				f = f.MapValue()
			}
			if e := f.Enum(); e != nil && e.IsClosed() {
				rep.add(diag.New(CodeLink, diag.Error, fieldSpan(fields.Get(j), rep),
					"Enum type %q is not an open enum, but is used in %q which is a proto3 message type.", e.FullName(), md.FullName()))
			}
		}
		checkMessages(md.Messages(), rep)
	}
}

// fieldSpan returns where field f is written, or its file alone.
func fieldSpan(f protoreflect.FieldDescriptor, rep *report) source.Span {
	path := f.ParentFile().Path()
	out := source.Span{File: path}
	loc := f.ParentFile().SourceLocations().ByDescriptor(f)
	if text := rep.set.Get(path); text != nil && loc.StartLine >= 0 && (loc.StartLine > 0 || loc.EndLine > 0 || loc.EndColumn > 0) {
		out.Start, out.End = text.At(loc.StartLine+1, loc.StartColumn+1), text.At(loc.EndLine+1, loc.EndColumn+1)
	}
	return out
}
