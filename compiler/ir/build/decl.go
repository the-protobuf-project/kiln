package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// file builds file id and everything declared in it.
func (b *builder) file(id ir.FileID, fd protoreflect.FileDescriptor) {
	m := b.m
	b.path = fd.Path()
	f := &m.Files[id]
	f.Name, f.File, f.Package = b.path, id, string(fd.Package())
	syntax(f, fd)
	b.imports(f, fd)
	b.declare(fd)

	firstResource := len(m.Resources)
	b.defAt = b.defAt[:0]
	b.options(&f.Node, fd.Options(), ownFile, uint32(id))
	f.Messages = b.messages(id, fd.Messages(), ir.Ref{}, nil)
	f.Enums = b.enumList(id, fd.Enums(), ir.Ref{})
	f.Services = b.services(id, fd.Services())
	f.Extensions = b.extensionList(id, fd.Extensions(), ir.Ref{})
	b.nestedStart[b.nMsg] = b.nNested
	if n := len(m.Resources) - firstResource; n > 0 {
		f.Resources = make([]uint32, n)
		for i := range f.Resources {
			f.Resources[i] = uint32(firstResource + i)
		}
	}
	b.spans(id, fd)
}

// messages builds mds and returns their indexes. table, when not nil, gets
// one slot per descriptor: the index of the message, or none for a map
// entry.
func (b *builder) messages(file ir.FileID, mds protoreflect.MessageDescriptors, parent ir.Ref, table []uint32) []uint32 {
	n := 0
	for i := range mds.Len() {
		if stored(mds.Get(i), table != nil) {
			n++
		}
	}
	list := b.takeU32(n)
	for i := range mds.Len() {
		md := mds.Get(i)
		if !stored(md, table != nil) {
			table[i] = none
			continue
		}
		idx := b.message(file, md, parent)
		list = append(list, idx)
		if table != nil {
			table[i] = idx
		}
	}
	return list
}

// message builds one message, its fields, and the messages and enums
// nested in it, and returns its index.
func (b *builder) message(file ir.FileID, md protoreflect.MessageDescriptor, parent ir.Ref) uint32 {
	m := b.m
	idx := b.nMsg
	b.nMsg++
	msg := &m.Messages[idx]
	msg.Name, msg.File, msg.Parent = string(md.FullName()), file, parent
	msg.JSONFormat = ownJSONFormat(md)
	b.options(&msg.Node, md.Options(), ownMessage, idx)

	oneofs := md.Oneofs()
	if oneofs.Len() > 0 {
		msg.Oneofs = b.takeOneofs(oneofs.Len())
		for i := range msg.Oneofs {
			od := oneofs.Get(i)
			msg.Oneofs[i] = ir.Oneof{Node: ir.Node{Name: string(od.Name())}, Synthetic: od.IsSynthetic()}
			b.options(&msg.Oneofs[i].Node, od.Options(), ownOneof, uint32(i))
		}
	}
	fields := md.Fields()
	msg.Fields = ir.Range{Start: b.nField, Len: uint32(fields.Len())}
	b.nField += msg.Fields.Len
	for i := range fields.Len() {
		b.field(file, idx, msg.Fields.At(i), fields.Get(i))
	}

	nested := md.Messages()
	b.nestedStart[idx] = b.nNested
	table := b.nestedAt[b.nNested : b.nNested+uint32(nested.Len())]
	b.nNested += uint32(nested.Len())
	self := ir.Ref{Kind: ir.KindMessage, Index: idx}
	msg.Nested = b.messages(file, nested, self, table)
	msg.Enums = b.enumList(file, md.Enums(), self)
	msg.Extensions = b.extensionList(file, md.Extensions(), self)
	msg.Local = local(md)
	msg.Extendable = fieldNumbers(md.ExtensionRanges())
	msg.Reserved = ir.Reserved{Numbers: fieldNumbers(md.ReservedRanges()), Names: names(md.ReservedNames())}
	return idx
}

// field builds field at of message parent.
func (b *builder) field(file ir.FileID, parent, at uint32, fd protoreflect.FieldDescriptor) {
	f := &b.m.Fields[at]
	f.Parent = parent
	if od := fd.ContainingOneof(); od != nil {
		f.Oneof = uint32(od.Index()) + 1
	}
	b.fieldInto(f, file, fd)
	b.options(&f.Node, fd.Options(), ownField, at)
}

// fieldInto sets what a field and an extension have in common.
func (b *builder) fieldInto(f *ir.Field, file ir.FileID, fd protoreflect.FieldDescriptor) {
	f.Name, f.File = string(fd.FullName()), file
	f.Number, f.JSONName = int32(fd.Number()), fd.JSONName()
	f.Encoding = encoding(fd)
	f.Default, f.HasDefault = defaultOf(fd)
	value := fd
	switch {
	case fd.IsMap():
		f.Card = ir.Map
		f.MapKey = scalarOf(fd.MapKey().Kind())
		value = fd.MapValue()
	case fd.IsList():
		f.Card = ir.Repeated
	case fd.HasPresence():
		f.Card = ir.Optional
	}
	f.Type = b.typeOf(f.Name, value)
}
