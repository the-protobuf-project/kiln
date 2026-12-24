// Package export writes the level 1 IR as JSON, for programs outside kiln.
//
// The format has a version and is described in docs/ir.md. It is a tree, as
// a person reads an API: a file holds its messages and a message its fields.
// What points elsewhere does so by full name, never by position, so the
// layout of ir.Module can change without changing the format.
package export

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Version names the format that JSON writes. Within one version, members are
// only added; changing or removing one makes a new version.
//
// The types of the format are in package irv1 of the abi module, which
// plugins import, so kiln and its plugins share one definition. docs/ir.md
// describes each member, and a test checks that it does.
const Version = irv1.Version

// JSON returns the files of m as JSON, in module order: those in files, or
// all when files is nil. The same module gives the same bytes.
func JSON(m *ir.Module, files []ir.FileID) ([]byte, error) {
	data, _, err := Indexed(m, files)
	return data, err
}

// Indexed is JSON, and also returns where each file is in it, in the same
// order.
func Indexed(m *ir.Module, files []ir.FileID) ([]byte, []Span, error) {
	want := map[ir.FileID]bool{}
	for _, f := range files {
		want[f] = true
	}
	w := writer{m: m}
	doc := irv1.Document{Version: Version, Files: []irv1.File{}}
	for i := range m.Files {
		if files == nil || want[ir.FileID(i)] {
			doc.Files = append(doc.Files, w.file(&m.Files[i]))
		}
	}
	return List(doc.Version, "files", doc.Files) // "map<string" stays readable
}

// writer turns the nodes of m into what is written.
type writer struct {
	m *ir.Module
	// in is the file that is being written.
	in ir.FileID
}

// file returns f with everything declared in it.
func (w writer) file(f *ir.File) irv1.File {
	w.in = f.File
	out := irv1.File{Node: w.node(&f.Node), Package: f.Package, Syntax: f.Syntax, Edition: f.Edition, JSONFormat: f.JSONFormat}
	public := map[ir.FileID]bool{}
	for _, id := range f.Public {
		public[id] = true
	}
	for _, id := range f.Imports {
		out.Imports = append(out.Imports, irv1.FileImport{Path: w.m.Files[id].Name, Public: public[id]})
	}
	for _, id := range f.OptionImports {
		out.Imports = append(out.Imports, irv1.FileImport{Path: w.m.Files[id].Name, Option: true})
	}
	w.source(&out, f)
	out.Messages = each(f.Messages, w.message)
	out.Enums = each(f.Enums, w.enum)
	out.Services = each(f.Services, w.service)
	out.Extensions = each(f.Extensions, w.extension)
	for _, i := range f.Resources {
		if w.m.Resources[i].Message.IsZero() {
			out.Resources = append(out.Resources, *w.resource(i))
		}
	}
	return out
}

// each returns what write makes of every index in list.
func each[T any](list []uint32, write func(uint32) T) []T {
	var out []T
	for _, i := range list {
		out = append(out, write(i))
	}
	return out
}

// run returns what write makes of every node in r.
func run[T any](r ir.Range, write func(uint32) T) []T {
	var out []T
	for i := r.Start; i < r.End(); i++ {
		out = append(out, write(i))
	}
	return out
}

// name returns the name of the node r points at, or "".
func (w writer) name(r ir.Ref) string {
	if n := w.m.Node(r); n != nil {
		return n.Name
	}
	return ""
}
