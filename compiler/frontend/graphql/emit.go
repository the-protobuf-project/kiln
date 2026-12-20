package graphql

import (
	"slices"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// layout puts the declarations into a module.
type layout struct {
	c        *compiler
	m        *ir.Module
	ids      map[string]ir.FileID
	top      map[string][]*decl // the declarations at the top level of each file
	refs     map[string]map[string]bool
	messages uint32
	enums    uint32
}

// module names everything and makes the API graph.
func (c *compiler) module() *ir.Module {
	c.names()
	l := &layout{c: c, m: &ir.Module{Sources: c.set}, ids: map[string]ir.FileID{}, top: map[string][]*decl{}, refs: map[string]map[string]bool{}}
	for _, d := range inOrder(c.decls) {
		l.top[d.span.File] = append(l.top[d.span.File], d)
		l.uses(d)
	}
	for _, s := range c.services {
		for _, m := range s.methods {
			l.ref(m.span.File, s.span.File)
			l.ref(m.span.File, m.out.home())
			l.ref(s.span.File, m.in.home())
			l.ref(s.span.File, m.out.home())
		}
	}
	files := l.files()
	for _, name := range files {
		for _, d := range l.top[name] {
			l.place(d)
		}
	}
	for _, name := range files {
		l.file(name)
	}
	c.source(l.m)
	return l.m
}

// home returns the name of the file that stores d: that of the declaration
// at the top level that it is in. A list of lists that an extension adds is
// written in the file of the extension, and stored in that of its type.
func (d *decl) home() string {
	for d.parent != nil {
		d = d.parent
	}
	return d.span.File
}

// ref says that what is written in the file from uses what is in the file to.
func (l *layout) ref(from, to string) {
	if from == to {
		return
	}
	if l.refs[from] == nil {
		l.refs[from] = map[string]bool{}
	}
	l.refs[from][to] = true
}

// uses records what the fields of d use. A field that an extension adds is
// written in the file of the extension, which uses the file of the type too.
// The file that stores d uses what the field holds as well, wherever the
// field is written.
func (l *layout) uses(d *decl) {
	for _, f := range d.fields {
		l.ref(f.span.File, d.span.File)
		for _, o := range append([]*outField{f}, f.args...) {
			if o.decl != nil {
				l.ref(f.span.File, o.decl.home())
				l.ref(d.home(), o.decl.home())
			}
		}
	}
	for _, n := range d.nested {
		l.uses(n)
	}
}

// files adds the files to the module and returns their names in order: what
// a file uses comes before it, unless the two use each other.
func (l *layout) files() []string {
	var out []string
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		for _, to := range sortedKeys(l.refs[name]) {
			visit(to)
		}
		out = append(out, name)
	}
	for _, f := range l.c.files {
		visit(f.name)
	}
	var comment string
	var described string
	for _, d := range l.c.schema {
		if d.desc != nil && !d.extend {
			comment, described = l.c.comment(d.desc, nil, nil), d.span.File
		}
	}
	for _, name := range out {
		id := ir.FileID(len(l.m.Files))
		l.ids[name] = id
		f := ir.File{Node: ir.Node{Name: name, File: id}, Package: l.c.pkg, Syntax: Syntax}
		if src := l.c.set.Get(name); src != nil {
			f.Span = source.Span{File: name, Start: src.Pos(0), End: src.Pos(len(src.Content))}
		}
		if name == described {
			f.Comment = comment
		}
		l.m.Files = append(l.m.Files, f)
	}
	return out
}

// sortedKeys returns the keys of set, sorted.
func sortedKeys(set map[string]bool) []string {
	var out []string
	for k := range set {
		out = append(out, k)
	}
	slices.Sort(out)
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
