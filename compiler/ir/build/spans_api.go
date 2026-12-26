package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"
)

// enum handles a location below enum idx.
func (s *spanner) enum(idx uint32, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	e := &s.b.m.Enums[idx]
	if s.decl(&e.Node, p, loc) || len(p) < 2 {
		return
	}
	switch p[0] {
	case tagEnumValue:
		if i, rest, ok := at(p, int(e.Values.Len)); ok {
			vi := e.Values.Start + i
			v := &s.b.m.EnumValues[vi]
			if !s.decl(&v.Node, rest, loc) && rest[0] == tagValueOptions {
				s.option(&v.Node, ownValue, vi, rest[1:], loc)
			}
		}
	case tagEnumOptions:
		s.option(&e.Node, ownEnum, idx, p[1:], loc)
	}
}

// service handles a location below service idx.
func (s *spanner) service(idx uint32, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	sv := &s.b.m.Services[idx]
	if s.decl(&sv.Node, p, loc) || len(p) < 2 {
		return
	}
	switch p[0] {
	case tagServiceMethod:
		if i, rest, ok := at(p, int(sv.Methods.Len)); ok {
			mi := sv.Methods.Start + i
			x := &s.b.m.Methods[mi]
			if !s.decl(&x.Node, rest, loc) && rest[0] == tagMethodOptions {
				s.option(&x.Node, ownMethod, mi, rest[1:], loc)
			}
		}
	case tagServiceOptions:
		s.option(&sv.Node, ownService, idx, p[1:], loc)
	}
}

// oneof handles a location below oneof i of message msg.
func (s *spanner) oneof(msg uint32, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	m := &s.b.m.Messages[msg]
	if i, rest, ok := at(p, len(m.Oneofs)); ok {
		o := &m.Oneofs[i]
		if !s.decl(&o.Node, rest, loc) && rest[0] == tagOneofOptions {
			s.option(&o.Node, ownOneof, i, rest[1:], loc)
		}
	}
}
