package patch

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// FieldOption returns the edit that adds option, such as
// "debug_redact = true", to a field. It returns no edit when the place
// cannot be found.
func (f *File) FieldOption(fd protoreflect.FieldDescriptor, option string) []diag.Edit {
	decl := f.Decl(fd)
	text := f.Text.Text(decl)
	at := strings.LastIndexByte(text, ';')
	if at < 0 || strings.HasSuffix(strings.TrimSpace(text), "}") {
		return nil // a group, or not a declaration
	}
	if !f.Path(f.PathOf(fd, tagFieldOption)).IsValid() {
		return []diag.Edit{insert(decl.File, f.Text.Pos(decl.Start.Offset+at), " ["+option+"]")}
	}
	closing := strings.LastIndexByte(text[:at], ']')
	if closing < 0 {
		return nil
	}
	end := len(strings.TrimRight(text[:closing], " \t\r\n"))
	pos := f.Text.Pos(decl.Start.Offset + end)
	sep := ", "
	if strings.Contains(text[end:closing], "\n") {
		// One option a line, as a formatter writes them.
		sep = ",\n" + f.Text.Indent(pos.Line)
	}
	return []diag.Edit{insert(decl.File, pos, sep+option)}
}

// MethodOption returns the edit that adds the statement stmt to the body of
// a method, making the body when there is none.
func (f *File) MethodOption(m protoreflect.MethodDescriptor, stmt string) []diag.Edit {
	decl := f.Decl(m)
	text := f.Text.Text(decl)
	if strings.HasSuffix(text, "}") {
		return f.inside(decl, stmt)
	}
	at := strings.LastIndexByte(text, ';')
	if at < 0 {
		return nil
	}
	indent := f.Text.Indent(decl.Start.Line)
	semi := source.Span{File: decl.File, Start: f.Text.Pos(decl.Start.Offset + at), End: f.Text.Pos(decl.Start.Offset + at + 1)}
	return []diag.Edit{{Span: semi, NewText: " {\n" + indent + "  " + stmt + "\n" + indent + "}"}}
}

// Inside returns the edit that adds text, a statement or a field of a
// message value, as the last thing in the braces s ends with.
func (f *File) Inside(s source.Span, text string) []diag.Edit {
	closing := strings.LastIndexByte(f.Text.Text(s), '}')
	if closing < 0 {
		return nil
	}
	s.End = f.Text.Pos(s.Start.Offset + closing + 1)
	return f.inside(s, text)
}

// inside is Inside for a span whose last byte is the closing brace.
func (f *File) inside(s source.Span, text string) []diag.Edit {
	brace := f.Text.Pos(s.End.Offset - 1)
	indent := f.Text.Indent(brace.Line)
	if len(indent) == brace.Col-1 {
		return []diag.Edit{insert(s.File, f.Text.At(brace.Line, 1), indent+"  "+text+"\n")}
	}
	open := strings.IndexByte(f.Text.Text(s), '{')
	inner := f.Text.Text(s)[open+1:]
	inner = strings.TrimRight(inner[:len(inner)-1], " \t")
	if strings.TrimSpace(inner) == "" {
		at := source.Span{File: s.File, Start: f.Text.Pos(s.Start.Offset + open + 1), End: brace}
		return []diag.Edit{{Span: at, NewText: "\n" + indent + "  " + text + "\n" + indent}}
	}
	if strings.Contains(inner, ", ") && !strings.HasSuffix(inner, ",") {
		text = ", " + text // a value whose fields are set apart by commas
	} else {
		text = " " + text
	}
	return []diag.Edit{insert(s.File, f.Text.Pos(s.Start.Offset+open+1+len(inner)), text)}
}

// Delete returns the edit that removes the option written at s, with the
// comma or the line it would leave behind.
func (f *File) Delete(s source.Span) []diag.Edit {
	data := f.Text.Content
	if strings.HasPrefix(f.Text.Text(s), "option") {
		return []diag.Edit{{Span: f.Text.Whole(s)}}
	}
	from, to := s.Start.Offset, s.End.Offset
	space := func(i int) bool { return i >= 0 && i < len(data) && strings.IndexByte(" \t\r\n", data[i]) >= 0 }
	before, after := from, to
	for space(before - 1) {
		before--
	}
	for space(after) {
		after++
	}
	if before == 0 || after >= len(data) {
		return nil
	}
	switch {
	case data[after] == ',': // not the last: take the comma and what follows it
		for to = after + 1; space(to); {
			to++
		}
	case data[before-1] == ',': // the last: take the comma before it
		from, to = before-1, after
		if data[after] == ']' && strings.Contains(string(data[s.End.Offset:after]), "\n") {
			to = s.End.Offset
		}
	case data[before-1] == '[' && data[after] == ']': // the only one: take the brackets
		from, to = before-1, after+1
		for space(from - 1) {
			from--
		}
	default:
		return nil
	}
	return []diag.Edit{{Span: source.Span{File: s.File, Start: f.Text.Pos(from), End: f.Text.Pos(to)}}}
}
