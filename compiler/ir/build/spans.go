package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Field numbers of google.protobuf.FileDescriptorProto and of the
// descriptor messages below it, as they appear in source code info paths.
const (
	tagName = 1 // name, in every descriptor message

	tagFileMessage, tagFileEnum, tagFileService, tagFileOptions          = 4, 5, 6, 8
	tagFileExtension, tagMessageExtension                                = 7, 6
	tagMessageField, tagMessageNested, tagMessageEnum, tagMessageOptions = 2, 3, 4, 7
	tagFieldOptions                                                      = 8
	tagEnumValue, tagEnumOptions                                         = 2, 3
	tagValueOptions                                                      = 3
	tagServiceMethod, tagServiceOptions                                  = 2, 3
	tagMethodOptions                                                     = 4
)

// spanner sets the spans and comments of one file from its source code
// info. It reads each location once and follows its path through the
// module by index, so no location is ever looked up.
type spanner struct {
	b  *builder
	id ir.FileID
	// cols converts locations in the file's content. It is nil when the
	// source set does not hold the file. Spans stay zero then; comments are
	// still set.
	cols *source.Columns
}

// spans sets the spans and comments of every node of file id.
func (b *builder) spans(id ir.FileID, fd protoreflect.FileDescriptor) {
	locs := fd.SourceLocations()
	s := spanner{b: b, id: id}
	if text := b.src.Get(fd.Path()); text != nil && locs.Len() > 0 {
		s.cols = source.NewColumns(text)
	}
	for i := range locs.Len() {
		loc := locs.Get(i)
		s.file(loc.Path, &loc)
	}
}

// at splits a path into the index of a child and the path below it. ok is
// false when the index is not below n.
func at(p protoreflect.SourcePath, n int) (i uint32, rest protoreflect.SourcePath, ok bool) {
	if len(p) < 2 || p[1] < 0 || int(p[1]) >= n {
		return 0, nil, false
	}
	return uint32(p[1]), p[2:], true
}

// file handles a location whose path starts at the file.
func (s *spanner) file(p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	f := &s.b.m.Files[s.id]
	if len(p) == 0 {
		f.Span = s.span(loc)
		return
	}
	switch p[0] {
	case tagFileMessage:
		if i, rest, ok := at(p, len(f.Messages)); ok {
			s.message(f.Messages[i], rest, loc)
		}
	case tagFileEnum:
		if i, rest, ok := at(p, len(f.Enums)); ok {
			s.enum(f.Enums[i], rest, loc)
		}
	case tagFileService:
		if i, rest, ok := at(p, len(f.Services)); ok {
			s.service(f.Services[i], rest, loc)
		}
	case tagFileExtension:
		s.extension(f.Extensions, p, loc)
	case tagFileOptions:
		s.option(&f.Node, ownFile, uint32(s.id), p[1:], loc)
	}
}

// decl handles a location that is a declaration or its name, and reports
// whether p was one of the two.
func (s *spanner) decl(n *ir.Node, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) bool {
	switch {
	case len(p) == 0:
		n.Span = s.span(loc)
		n.Comment = comment(loc.LeadingComments)
		return true
	case len(p) == 1 && p[0] == tagName:
		// A name outside its declaration would not verify.
		if name := s.span(loc); !n.Span.IsValid() || n.Span.Contains(name) {
			n.NameSpan = name
		}
		return true
	}
	return false
}

// message handles a location below message idx.
func (s *spanner) message(idx uint32, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	b := s.b
	for {
		msg := &b.m.Messages[idx]
		if s.decl(&msg.Node, p, loc) || len(p) < 2 {
			return
		}
		switch p[0] {
		case tagMessageField:
			if i, rest, ok := at(p, int(msg.Fields.Len)); ok {
				fi := msg.Fields.Start + i
				f := &b.m.Fields[fi]
				if !s.decl(&f.Node, rest, loc) && rest[0] == tagFieldOptions {
					s.option(&f.Node, ownField, fi, rest[1:], loc)
				}
			}
			return
		case tagMessageNested:
			table := b.nestedAt[b.nestedStart[idx]:b.nestedStart[idx+1]]
			i, rest, ok := at(p, len(table))
			if !ok || table[i] == none {
				return
			}
			idx, p = table[i], rest
		case tagMessageEnum:
			if i, rest, ok := at(p, len(msg.Enums)); ok {
				s.enum(msg.Enums[i], rest, loc)
			}
			return
		case tagMessageExtension:
			s.extension(msg.Extensions, p, loc)
			return
		case tagMessageOptions:
			s.option(&msg.Node, ownMessage, idx, p[1:], loc)
			return
		default:
			return
		}
	}
}

// extension handles a location below one of the extensions in list. p starts
// with the number of the list in its descriptor.
func (s *spanner) extension(list []uint32, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	if i, rest, ok := at(p, len(list)); ok {
		x := &s.b.m.Extensions[list[i]]
		if !s.decl(&x.Node, rest, loc) && rest[0] == tagFieldOptions {
			s.option(&x.Node, ownExtension, list[i], rest[1:], loc)
		}
	}
}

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
