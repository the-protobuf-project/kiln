package patch

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// Field numbers of the places that name a type.
const (
	tagFieldType              = 6
	tagMethodIn, tagMethodOut = 2, 3
)

// Rename returns the edits that give d the name to: in its declaration, and
// for a message or an enum wherever a field or a method of files names it.
// Text inside strings, such as the path of an HTTP rule, is left alone.
func Rename(files []*File, d protoreflect.Descriptor, to string) []diag.Edit {
	old := string(d.Name())
	var out []diag.Edit
	for _, f := range files {
		if f.Desc.Path() == d.ParentFile().Path() {
			at := f.Name(d)
			if f.Text.Text(at) != old {
				return nil
			}
			out = append([]diag.Edit{{Span: at, NewText: to}}, out...)
		}
		f.uses(d.FullName(), func(path protoreflect.SourcePath) {
			if at := f.word(f.Path(path), old); at.IsValid() {
				out = append(out, diag.Edit{Span: at, NewText: to})
			}
		})
	}
	return out
}

// uses calls found with the path of every place in f that names the type.
func (f *File) uses(name protoreflect.FullName, found func(protoreflect.SourcePath)) {
	is := func(d protoreflect.Descriptor) bool { return d != nil && d.FullName() == name }
	field := func(fd protoreflect.FieldDescriptor) {
		msg, enum := fd.Message(), fd.Enum()
		if fd.IsMap() {
			msg, enum = fd.MapValue().Message(), fd.MapValue().Enum()
		}
		if (msg != nil && is(msg)) || (enum != nil && is(enum)) {
			found(f.PathOf(fd, tagFieldType))
		}
	}
	var messages func(list protoreflect.MessageDescriptors)
	messages = func(list protoreflect.MessageDescriptors) {
		for i := range list.Len() {
			m := list.Get(i)
			if m.IsMapEntry() {
				continue
			}
			for j := range m.Fields().Len() {
				field(m.Fields().Get(j))
			}
			messages(m.Messages())
		}
	}
	messages(f.Desc.Messages())
	for i := range f.Desc.Services().Len() {
		methods := f.Desc.Services().Get(i).Methods()
		for j := range methods.Len() {
			m := methods.Get(j)
			if is(m.Input()) {
				found(f.PathOf(m, tagMethodIn))
			}
			if is(m.Output()) {
				found(f.PathOf(m, tagMethodOut))
			}
		}
	}
}
