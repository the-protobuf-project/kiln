// Package patch makes the edits that fixes are built from: adding an import
// or an option to a proto file, deleting an option, and renaming.
//
// Every function returns edits for a diag.Suggestion and changes nothing. An
// edit keeps the file's layout: a new statement goes on its own line, with
// the indentation of its neighbours, after the last one of its kind.
package patch

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Field numbers in source code info paths; see descriptor.proto.
const (
	tagName                                         = 1
	tagPackage, tagImport, tagFileOption, tagSyntax = 2, 3, 8, 12
	tagFieldOption, tagMethodOption                 = 8, 4
)

// File is a proto file as both its descriptor and its text.
type File struct {
	// Desc is the linked descriptor of the file.
	Desc protoreflect.FileDescriptor
	// Text is what was compiled into Desc.
	Text *source.File

	cols *source.Columns
}

// New returns the File of fd, or nil when set does not hold its text.
func New(fd protoreflect.FileDescriptor, set *source.Set) *File {
	text := set.Get(fd.Path())
	if text == nil {
		return nil
	}
	return &File{Desc: fd, Text: text, cols: source.NewColumns(text)}
}

// Range converts the range of a source code info location, which has three
// or four numbers, to a span.
func (f *File) Range(r []int32) source.Span {
	switch len(r) {
	case 3:
		return f.cols.Span(int(r[0]), int(r[1]), int(r[0]), int(r[2]))
	case 4:
		return f.cols.Span(int(r[0]), int(r[1]), int(r[2]), int(r[3]))
	}
	return source.Span{}
}

// Path returns the span of the location at path, or the zero span when the
// file has none.
func (f *File) Path(path protoreflect.SourcePath) source.Span {
	loc := f.Desc.SourceLocations().ByPath(path)
	if loc.Path == nil {
		return source.Span{}
	}
	return f.cols.Span(loc.StartLine, loc.StartColumn, loc.EndLine, loc.EndColumn)
}

// PathOf returns the source code info path of d followed by more.
func (f *File) PathOf(d protoreflect.Descriptor, more ...int32) protoreflect.SourcePath {
	path := f.Desc.SourceLocations().ByDescriptor(d).Path
	return append(append(protoreflect.SourcePath(nil), path...), more...)
}

// Decl returns the span of the whole declaration of d.
func (f *File) Decl(d protoreflect.Descriptor) source.Span { return f.Path(f.PathOf(d)) }

// Name returns the span of the name of d.
func (f *File) Name(d protoreflect.Descriptor) source.Span { return f.Path(f.PathOf(d, tagName)) }

// Package returns the span of the package statement.
func (f *File) Package() source.Span { return f.Path(protoreflect.SourcePath{tagPackage}) }

// insert returns the edit that puts text at pos.
func insert(file string, pos source.Pos, text string) diag.Edit {
	return diag.Edit{Span: source.Span{File: file, Start: pos, End: pos}, NewText: text}
}

// below returns the edit that puts stmt on a new line below the line where s
// ends. A gap leaves an empty line between them.
func (f *File) below(s source.Span, stmt string, gap bool) diag.Edit {
	if gap {
		stmt = "\n" + stmt
	}
	if s.End.Line >= f.Text.LineCount() {
		return insert(s.File, f.Text.Pos(len(f.Text.Content)), "\n"+stmt)
	}
	return insert(s.File, f.Text.At(s.End.Line+1, 1), stmt+"\n")
}

// last returns the span of the last statement whose path starts with tag.
func (f *File) last(tag int32) source.Span {
	var out source.Span
	locs := f.Desc.SourceLocations()
	for i := range locs.Len() {
		loc := locs.Get(i)
		if len(loc.Path) == 0 || loc.Path[0] != tag {
			continue
		}
		s := f.cols.Span(loc.StartLine, loc.StartColumn, loc.EndLine, loc.EndColumn)
		if s.IsValid() && (!out.IsValid() || out.End.Before(s.End)) {
			out = s
		}
	}
	return out
}

// Import returns the edit that imports path, or no edit when the file
// imports it already.
func (f *File) Import(path string) []diag.Edit {
	imports := f.Desc.Imports()
	for i := range imports.Len() {
		if imports.Get(i).Path() == path {
			return nil
		}
	}
	stmt := "import \"" + path + "\";"
	if at := f.last(tagImport); at.IsValid() {
		return []diag.Edit{f.below(at, stmt, false)}
	}
	for _, tag := range []int32{tagPackage, tagSyntax} {
		if at := f.last(tag); at.IsValid() {
			return []diag.Edit{f.below(at, stmt, true)}
		}
	}
	return []diag.Edit{insert(f.Text.Path, f.Text.Pos(0), stmt+"\n")}
}

// FileOption returns the edit that adds the statement stmt, such as
// "option java_multiple_files = true;", to the options of the file.
func (f *File) FileOption(stmt string) diag.Edit {
	if at := f.last(tagFileOption); at.IsValid() {
		return f.below(at, stmt, false)
	}
	for _, tag := range []int32{tagImport, tagPackage, tagSyntax} {
		if at := f.last(tag); at.IsValid() {
			return f.below(at, stmt, true)
		}
	}
	return insert(f.Text.Path, f.Text.Pos(0), stmt+"\n")
}

// word returns the span of the last occurrence of name in s that stands on
// its own, or the zero span.
func (f *File) word(s source.Span, name string) source.Span {
	text := f.Text.Text(s)
	for end := len(text); ; {
		i := strings.LastIndex(text[:end], name)
		if i < 0 {
			return source.Span{}
		}
		after := i + len(name)
		if (i == 0 || !wordByte(text[i-1])) && (after == len(text) || !wordByte(text[after])) {
			at := s.Start.Offset + i
			return source.Span{File: s.File, Start: f.Text.Pos(at), End: f.Text.Pos(at + len(name))}
		}
		end = after - 1
	}
}

// wordByte reports whether c can be part of an identifier.
func wordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
