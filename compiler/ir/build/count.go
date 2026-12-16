package build

import (
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// counts is how many nodes of each kind the module will hold.
type counts struct {
	msgs, fields, nested, oneofs, enums, values, services, methods, imports, extensions int
}

// extKey names an extension by the message it extends and its number.
type extKey struct {
	extendee protoreflect.FullName
	number   protowire.Number
}

// count walks every file once, allocates each slice of the module at its
// final size, and indexes the extensions of the options messages.
func (b *builder) count() {
	var c counts
	b.exts = map[extKey]protoreflect.FieldDescriptor{}
	for _, fd := range b.files {
		c.imports += fd.Imports().Len()
		b.extensions(&c, fd.Extensions())
		b.countMessages(&c, fd.Messages(), false)
		countEnums(&c, fd.Enums())
		services := fd.Services()
		c.services += services.Len()
		for i := range services.Len() {
			c.methods += services.Get(i).Methods().Len()
		}
	}
	m := b.m
	m.Files = make([]ir.File, len(b.files))
	m.Messages = make([]ir.Message, c.msgs)
	m.Fields = make([]ir.Field, c.fields)
	m.Enums = make([]ir.Enum, c.enums)
	m.EnumValues = make([]ir.EnumValue, c.values)
	m.Services = make([]ir.Service, c.services)
	m.Methods = make([]ir.Method, c.methods)
	m.Extensions = make([]ir.Extension, c.extensions)
	b.msgs = make(map[protoreflect.FullName]uint32, c.msgs)
	b.enums = make(map[protoreflect.FullName]uint32, c.enums)
	b.types = map[string]struct{}{}
	b.nestedAt = make([]uint32, c.nested)
	b.nestedStart = make([]uint32, c.msgs+1)
	// Every message, enum, service and extension is listed once: by its file
	// or by the message it is nested in.
	b.u32 = make([]uint32, c.msgs+c.enums+c.services+c.extensions)
	b.oneofs = make([]ir.Oneof, c.oneofs)
	b.fileID = make([]ir.FileID, c.imports)
	for i, t := range typedExts {
		x := b.exts[extKey{optionsOf[t.own], t.num}]
		if x != nil && x.FullName() != t.name {
			b.shadowed |= 1 << i
		}
	}
}

// stored reports whether a message gets a node. The entry message of a map
// field does not: the field holds its key and value types.
func stored(md protoreflect.MessageDescriptor, nested bool) bool {
	return !nested || !md.IsMapEntry()
}

// countMessages adds mds and everything nested in them to c.
func (b *builder) countMessages(c *counts, mds protoreflect.MessageDescriptors, nested bool) {
	for i := range mds.Len() {
		md := mds.Get(i)
		if !stored(md, nested) {
			continue
		}
		c.msgs++
		c.fields += md.Fields().Len()
		c.oneofs += md.Oneofs().Len()
		c.nested += md.Messages().Len()
		b.extensions(c, md.Extensions())
		b.countMessages(c, md.Messages(), true)
		countEnums(c, md.Enums())
	}
}

// countEnums adds eds and their values to c.
func countEnums(c *counts, eds protoreflect.EnumDescriptors) {
	c.enums += eds.Len()
	for i := range eds.Len() {
		c.values += eds.Get(i).Values().Len()
	}
}

// extensions counts xds and indexes the ones of the google.protobuf options
// messages, so that an option can be named, and a packed one split, even
// when the front end left it as an unknown field.
func (b *builder) extensions(c *counts, xds protoreflect.ExtensionDescriptors) {
	c.extensions += xds.Len()
	for i := range xds.Len() {
		xd := xds.Get(i)
		on := xd.ContainingMessage()
		if on == nil || !strings.HasPrefix(string(on.FullName()), "google.protobuf.") {
			continue
		}
		key := extKey{on.FullName(), xd.Number()}
		if _, taken := b.exts[key]; !taken {
			b.exts[key] = xd
		}
	}
}

// declare numbers the messages and enums of fd in the order they will be
// built, so that a field can name a type declared after it.
func (b *builder) declare(fd protoreflect.FileDescriptor) {
	b.declareMessages(fd.Messages(), false)
	b.declareEnums(fd.Enums())
}

// declareMessages numbers mds and everything nested in them.
func (b *builder) declareMessages(mds protoreflect.MessageDescriptors, nested bool) {
	for i := range mds.Len() {
		md := mds.Get(i)
		if !stored(md, nested) {
			continue
		}
		if _, dup := b.msgs[md.FullName()]; dup {
			b.errorf(CodeDuplicate, "message %s is declared more than once", md.FullName())
		} else {
			b.msgs[md.FullName()] = b.dMsg
		}
		b.dMsg++
		b.declareMessages(md.Messages(), true)
		b.declareEnums(md.Enums())
	}
}

// declareEnums numbers eds.
func (b *builder) declareEnums(eds protoreflect.EnumDescriptors) {
	for i := range eds.Len() {
		name := eds.Get(i).FullName()
		if _, dup := b.enums[name]; dup {
			b.errorf(CodeDuplicate, "enum %s is declared more than once", name)
		} else {
			b.enums[name] = b.dEnum
		}
		b.dEnum++
	}
}
