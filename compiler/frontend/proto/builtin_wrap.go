package proto

import (
	"strconv"
	"strings"
	"sync"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// commentedFile is a built-in file as linked into the binary, with the source
// locations of its text. Everything else is the linked file's, so that the
// types of its options stay those of the Go packages.
type commentedFile struct {
	protoreflect.FileDescriptor
	locs    *locations
	imports fileImports
}

// SourceLocations implements protoreflect.FileDescriptor.
func (f *commentedFile) SourceLocations() protoreflect.SourceLocations { return f.locs }

// Imports implements protoreflect.FileDescriptor. The files it imports carry
// their comments too.
func (f *commentedFile) Imports() protoreflect.FileImports { return f.imports }

// fileImports are the imports of a commentedFile. It holds the imports of the
// linked file, for what protoreflect keeps for itself.
type fileImports struct {
	protoreflect.FileImports
	list []protoreflect.FileImport
}

// Len implements protoreflect.FileImports.
func (i fileImports) Len() int { return len(i.list) }

// Get implements protoreflect.FileImports.
func (i fileImports) Get(n int) protoreflect.FileImport { return i.list[n] }

// locations are the source locations of one file.
type locations struct {
	protoreflect.SourceLocations                             // the linked file's, for what protoreflect keeps for itself
	file                         protoreflect.FileDescriptor // the file these locations are of
	list                         []protoreflect.SourceLocation
	once                         sync.Once
	paths                        map[string]int
}

// newLocations converts info to what protoreflect gives.
func newLocations(fd protoreflect.FileDescriptor, info *descriptorpb.SourceCodeInfo) *locations {
	l := &locations{SourceLocations: fd.SourceLocations(), file: fd, list: make([]protoreflect.SourceLocation, len(info.Location))}
	for i, loc := range info.Location {
		s := loc.Span
		out := protoreflect.SourceLocation{
			Path:                    protoreflect.SourcePath(loc.Path),
			LeadingDetachedComments: loc.LeadingDetachedComments,
			LeadingComments:         loc.GetLeadingComments(),
			TrailingComments:        loc.GetTrailingComments(),
		}
		switch len(s) {
		case 3:
			out.StartLine, out.StartColumn, out.EndLine, out.EndColumn = int(s[0]), int(s[1]), int(s[0]), int(s[2])
		case 4:
			out.StartLine, out.StartColumn, out.EndLine, out.EndColumn = int(s[0]), int(s[1]), int(s[2]), int(s[3])
		}
		l.list[i] = out
	}
	return l
}

// Len implements protoreflect.SourceLocations.
func (l *locations) Len() int { return len(l.list) }

// Get implements protoreflect.SourceLocations.
func (l *locations) Get(i int) protoreflect.SourceLocation { return l.list[i] }

// ByPath implements protoreflect.SourceLocations. Of several locations at one
// path it returns the first.
func (l *locations) ByPath(p protoreflect.SourcePath) protoreflect.SourceLocation {
	l.once.Do(func() {
		l.paths = make(map[string]int, len(l.list))
		for i, loc := range l.list {
			if _, ok := l.paths[key(loc.Path)]; !ok {
				l.paths[key(loc.Path)] = i
			}
		}
	})
	if i, ok := l.paths[key(p)]; ok {
		return l.list[i]
	}
	return protoreflect.SourceLocation{}
}

// ByDescriptor implements protoreflect.SourceLocations. A descriptor of
// another file has no location here.
func (l *locations) ByDescriptor(d protoreflect.Descriptor) protoreflect.SourceLocation {
	if pf := d.ParentFile(); pf == nil || pf.Path() != l.file.Path() {
		return protoreflect.SourceLocation{}
	}
	p, ok := pathOf(d)
	if !ok {
		return protoreflect.SourceLocation{}
	}
	return l.ByPath(p)
}

// key makes p a map key.
func key(p protoreflect.SourcePath) string {
	var b strings.Builder
	for _, n := range p {
		b.WriteString(strconv.Itoa(int(n)))
		b.WriteByte(',')
	}
	return b.String()
}

// Field numbers of descriptor.proto that make up a source path.
const (
	fileMessage, fileEnum, fileService, fileExtension = 4, 5, 6, 7
	messageField, messageNested, messageEnum          = 2, 3, 4
	messageExtension, messageOneof                    = 6, 8
	enumValue, serviceMethod                          = 2, 2
)

// pathOf returns the source path of d. ok is false for a kind of descriptor
// that has none.
func pathOf(d protoreflect.Descriptor) (path protoreflect.SourcePath, ok bool) {
	if _, isFile := d.(protoreflect.FileDescriptor); isFile {
		return protoreflect.SourcePath{}, true
	}
	parent := d.Parent()
	if parent == nil {
		return nil, false
	}
	var tag int32
	switch d.(type) {
	case protoreflect.MessageDescriptor:
		tag = fileMessage
		if _, nested := parent.(protoreflect.MessageDescriptor); nested {
			tag = messageNested
		}
	case protoreflect.EnumDescriptor:
		tag = fileEnum
		if _, nested := parent.(protoreflect.MessageDescriptor); nested {
			tag = messageEnum
		}
	case protoreflect.FieldDescriptor:
		tag = messageField
		if f := d.(protoreflect.FieldDescriptor); f.IsExtension() {
			tag = fileExtension
			if _, nested := parent.(protoreflect.MessageDescriptor); nested {
				tag = messageExtension
			}
		}
	case protoreflect.OneofDescriptor:
		tag = messageOneof
	case protoreflect.EnumValueDescriptor:
		tag = enumValue
	case protoreflect.ServiceDescriptor:
		tag = fileService
	case protoreflect.MethodDescriptor:
		tag = serviceMethod
	default:
		return nil, false
	}
	if _, isFile := parent.(protoreflect.FileDescriptor); isFile {
		return protoreflect.SourcePath{tag, int32(d.Index())}, true
	}
	up, ok := pathOf(parent)
	if !ok {
		return nil, false
	}
	return append(up, tag, int32(d.Index())), true
}
