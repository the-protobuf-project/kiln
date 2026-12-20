package openapi

import (
	"sort"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/build"
)

// homes gives the file of each message of protobuf that a schema can become.
var homes = map[string]protoreflect.FileDescriptor{
	anyValue: structpb.File_google_protobuf_struct_proto, anyObject: structpb.File_google_protobuf_struct_proto,
	nothing: emptypb.File_google_protobuf_empty_proto, timestamp: timestamppb.File_google_protobuf_timestamp_proto,
}

// layout puts the declarations into a module.
type layout struct {
	c *compiler
	m *ir.Module
	// ids holds the place of each document, known the messages of protobuf.
	ids   map[*doc]ir.FileID
	known map[string]ir.Ref
	// top holds the declarations at the top level of each document.
	top      map[*doc][]*decl
	messages uint32
	enums    uint32
}

// module makes the API graph, or returns nil after an error.
func (c *compiler) module() *ir.Module {
	if c.rep.Failed() {
		return nil
	}
	c.names()
	l := &layout{c: c, ids: map[*doc]ir.FileID{}, known: map[string]ir.Ref{}, top: map[*doc][]*decl{}}
	l.protobuf()
	files := l.files()
	for _, d := range inOrder(c.decls) {
		file := c.byName[d.span.File]
		l.top[file] = append(l.top[file], d)
	}
	for _, d := range files {
		for _, one := range l.top[d] {
			l.place(one)
		}
	}
	for _, d := range files {
		l.file(d)
	}
	c.source(l.m)
	return l.m
}

// protobuf starts the module with the messages of protobuf that are used. They
// are built as they are for protos, so the graph has the same.
func (l *layout) protobuf() {
	used := map[string]bool{}
	var visit func(d *decl)
	visit = func(d *decl) {
		for _, f := range d.fields {
			used[f.known] = true
		}
		for _, n := range d.nested {
			visit(n)
		}
	}
	for _, d := range l.c.decls {
		visit(d)
	}
	for _, s := range l.c.services {
		for _, m := range s.methods {
			used[m.out.known] = true
		}
	}
	var files []protoreflect.FileDescriptor
	for name, file := range homes { // Module sorts them
		if used[name] {
			files = append(files, file)
		}
	}
	made := build.Module(files, nil, diag.Discard)
	for name := range homes {
		if r, ok := made.Lookup(name); ok {
			l.known[name] = r
		}
	}
	// The module that was looked at keeps what it found, so start another.
	l.m = &ir.Module{
		Files: made.Files, Messages: made.Messages, Fields: made.Fields, Enums: made.Enums, EnumValues: made.EnumValues,
		Sources: l.c.set,
	}
	l.messages, l.enums = uint32(len(made.Messages)), uint32(len(made.Enums))
}

// files adds the documents to the module and returns them in order: what a
// file refers to comes before it, unless the two refer to each other.
func (l *layout) files() []*doc {
	var out []*doc
	seen := map[*doc]bool{}
	var visit func(d *doc)
	visit = func(d *doc) {
		if seen[d] {
			return
		}
		seen[d] = true
		for _, to := range d.refs {
			visit(to)
		}
		out = append(out, d)
	}
	all := append([]*doc(nil), l.c.order...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].name < all[j].name })
	for _, d := range all {
		visit(d)
	}
	for _, d := range out {
		l.ids[d] = ir.FileID(len(l.m.Files))
		f := ir.File{Node: ir.Node{Name: d.name, File: l.ids[d]}, Package: d.pkg, Syntax: Syntax, Edition: d.edition}
		f.Span = d.root.span
		if d.whole {
			info := d.root.get("info")
			title, _ := info.find("title")
			f.NameSpan, f.Comment = title.val.span, comment(info)
			l.c.fileSource(&f, d)
		}
		l.m.Files = append(l.m.Files, f)
	}
	return out
}

// place decides where d and what is in it will be stored, in the order that
// file stores them, so that a field can point at what comes later.
func (l *layout) place(d *decl) {
	if d.isEnum {
		d.ref = ir.Ref{Kind: ir.KindEnum, Index: l.enums}
		l.enums++
		return
	}
	d.ref = ir.Ref{Kind: ir.KindMessage, Index: l.messages}
	l.messages++
	for _, n := range inOrder(d.nested) {
		l.place(n)
	}
}

// file stores what d declares, and what it imports.
func (l *layout) file(d *doc) {
	f := &l.m.Files[l.ids[d]]
	imports := map[ir.FileID]bool{}
	uses := func(t typ) {
		if t.known != "" {
			imports[l.m.Messages[l.known[t.known].Index].File] = true
		}
	}
	for _, one := range l.top[d] {
		if one.isEnum {
			f.Enums = append(f.Enums, one.ref.Index)
		} else {
			f.Messages = append(f.Messages, one.ref.Index)
		}
		l.decl(one, ir.Ref{}, uses)
	}
	for _, s := range l.c.services {
		if s.file == d {
			f.Services = append(f.Services, uint32(len(l.m.Services)))
			l.service(s, uses)
		}
	}
	for id := range imports {
		f.Imports = append(f.Imports, id)
	}
	sort.Slice(f.Imports, func(i, j int) bool { return f.Imports[i] < f.Imports[j] })
	for _, to := range d.refs {
		f.Imports = append(f.Imports, l.ids[to])
	}
}
