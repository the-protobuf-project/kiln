package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// enumList builds eds and returns their indexes.
func (b *builder) enumList(file ir.FileID, eds protoreflect.EnumDescriptors, parent ir.Ref) []uint32 {
	list := b.takeU32(eds.Len())
	for i := range eds.Len() {
		list = append(list, b.enum(file, eds.Get(i), parent))
	}
	return list
}

// enum builds one enum and its values, and returns its index.
func (b *builder) enum(file ir.FileID, ed protoreflect.EnumDescriptor, parent ir.Ref) uint32 {
	m := b.m
	idx := b.nEnum
	b.nEnum++
	e := &m.Enums[idx]
	e.Name, e.File, e.Parent = string(ed.FullName()), file, parent
	e.Closed, e.Local, e.JSONFormat = ed.IsClosed(), local(ed), ownJSONFormat(ed)
	e.Reserved = ir.Reserved{Numbers: enumNumbers(ed.ReservedRanges()), Names: names(ed.ReservedNames())}
	b.options(&e.Node, ed.Options(), ownEnum, idx)
	values := ed.Values()
	e.Values = ir.Range{Start: b.nValue, Len: uint32(values.Len())}
	b.nValue += e.Values.Len
	for i := range values.Len() {
		vd := values.Get(i)
		at := e.Values.At(i)
		v := &m.EnumValues[at]
		v.Name, v.File, v.Parent, v.Number = string(vd.FullName()), file, idx, int32(vd.Number())
		b.options(&v.Node, vd.Options(), ownValue, at)
	}
	return idx
}

// services builds sds and returns their indexes.
func (b *builder) services(file ir.FileID, sds protoreflect.ServiceDescriptors) []uint32 {
	m := b.m
	list := b.takeU32(sds.Len())
	for i := range sds.Len() {
		sd := sds.Get(i)
		idx := b.nService
		b.nService++
		list = append(list, idx)
		s := &m.Services[idx]
		s.Name, s.File = string(sd.FullName()), file
		b.options(&s.Node, sd.Options(), ownService, idx)
		methods := sd.Methods()
		s.Methods = ir.Range{Start: b.nMethod, Len: uint32(methods.Len())}
		b.nMethod += s.Methods.Len
		for j := range methods.Len() {
			b.method(file, idx, s.Methods.At(j), methods.Get(j))
		}
	}
	return list
}

// method builds method at of service parent.
func (b *builder) method(file ir.FileID, parent, at uint32, md protoreflect.MethodDescriptor) {
	x := &b.m.Methods[at]
	x.Name, x.File, x.Parent = string(md.FullName()), file, parent
	x.Input = b.messageRef(x.Name, "request", md.Input())
	x.Output = b.messageRef(x.Name, "response", md.Output())
	x.ClientStreaming, x.ServerStreaming = md.IsStreamingClient(), md.IsStreamingServer()
	b.options(&x.Node, md.Options(), ownMethod, at)
}
