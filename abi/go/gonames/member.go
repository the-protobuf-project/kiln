// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import "google.golang.org/protobuf/reflect/protoreflect"

// members holds the names of the fields and the oneofs of one message.
type members struct {
	fields map[protoreflect.Name]member
	oneofs map[protoreflect.Name]member
}

// member is the Go name of a field or a oneof, and the type made for it.
type member struct{ name, typ string }

// Field returns the name of the struct field of fd, such as "AuthorId"; its
// getter is "Get" and that name. A name that would clash with a method of
// the message, or with a getter, ends in underscores: the field "reset" is
// "Reset_". For an extension it is the name alone, in camel case.
func (n *Names) Field(fd protoreflect.FieldDescriptor) string {
	if md := fd.ContainingMessage(); !fd.IsExtension() && md != nil {
		return n.membersOf(md).fields[fd.Name()].name
	}
	return CamelCase(string(fd.Name()))
}

// OneofWrapper returns the struct type that holds fd when it is the member
// of its oneof that is set: "Book_Isbn". It ends in an underscore when a
// message or an enum nested in the same message has that name. For a field
// in no oneof, protoc-gen-go writes no such type.
func (n *Names) OneofWrapper(fd protoreflect.FieldDescriptor) Ident {
	md := fd.ContainingMessage()
	if fd.IsExtension() || md == nil {
		return Ident{}
	}
	return n.ident(fd, n.membersOf(md).fields[fd.Name()].typ)
}

// Oneof returns the name of the struct field of a oneof, such as "Kind".
func (n *Names) Oneof(od protoreflect.OneofDescriptor) string {
	md, _ := od.Parent().(protoreflect.MessageDescriptor)
	return n.membersOf(md).oneofs[od.Name()].name
}

// OneofInterface returns the interface type of the struct field of a oneof,
// which each OneofWrapper of its fields implements: "isBook_Kind". It is not
// exported, so only code in the same package can name it.
func (n *Names) OneofInterface(od protoreflect.OneofDescriptor) Ident {
	md, _ := od.Parent().(protoreflect.MessageDescriptor)
	return n.ident(od, "is"+n.membersOf(md).oneofs[od.Name()].typ)
}

// methods are the names a message has before its fields are named.
var methods = []string{"Reset", "String", "ProtoMessage", "Marshal", "Unmarshal", "ExtensionRangeArray", "ExtensionMap", "Descriptor"}

// membersOf names the fields and the oneofs of md, in the order written,
// which decides who gets the underscore when two names clash.
func (n *Names) membersOf(md protoreflect.MessageDescriptor) *members {
	if m, ok := n.members[md.FullName()]; ok {
		return m
	}
	m := &members{fields: map[protoreflect.Name]member{}, oneofs: map[protoreflect.Name]member{}}
	n.members[md.FullName()] = m
	used := map[string]bool{}
	for _, name := range methods {
		used[name] = true
	}
	// unique adds underscores to name until it is free. A oneof counts as
	// having no getter, which is not so; protoc-gen-go keeps it that way.
	unique := func(name string, getter bool) string {
		for used[name] || (getter && used["Get"+name]) {
			name += "_"
		}
		used[name], used["Get"+name] = true, getter
		return name
	}
	msg := n.typ(md).Name + "_"
	taken := map[string]bool{}
	for i := range md.Messages().Len() {
		taken[n.typ(md.Messages().Get(i)).Name] = true
	}
	for i := range md.Enums().Len() {
		taken[n.typ(md.Enums().Get(i)).Name] = true
	}
	for i := range md.Fields().Len() {
		fd := md.Fields().Get(i)
		name := unique(CamelCase(string(fd.Name())), true)
		typ := msg + name
		od := fd.ContainingOneof()
		if od != nil && od.Fields().Get(0).Name() == fd.Name() {
			o := unique(CamelCase(string(od.Name())), false)
			m.oneofs[od.Name()] = member{name: o, typ: msg + o}
		}
		for od != nil && taken[typ] {
			typ += "_"
		}
		m.fields[fd.Name()] = member{name: name, typ: typ}
	}
	return m
}
