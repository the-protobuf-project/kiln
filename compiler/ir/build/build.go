// Package build turns linked descriptors into the level 1 IR.
//
// Module takes the file descriptors a front end produced and returns an
// ir.Module that holds them and every file they import. It works in three
// steps. It orders the files so that an import always comes before its
// importer. It counts every node, so that each slice of the module is
// allocated once. Then it fills the nodes file by file and reads the
// source code info of each file once, to set spans and comments.
//
// The standard google.api options are decoded from their wire form into
// the typed fields of the IR. Every other option is kept as bytes in
// Node.Options. Nothing here depends on how the front end represents an
// extension: a generated type, a dynamic type and an unknown field all
// have the same wire form.
package build

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The diagnostic codes this package reports. Each one is an error.
const (
	// CodeUnresolved is an import, a field type or a method type that
	// names something the descriptors do not hold.
	CodeUnresolved = "kiln::ir-build::unresolved"
	// CodeDuplicate is a message or an enum that is declared more than
	// once in the module, or a resource type that two messages of one
	// package claim. The first one is kept.
	CodeDuplicate = "kiln::ir-build::duplicate"
	// CodeOption is an option whose value cannot be read or cannot be
	// held by the IR.
	CodeOption = "kiln::ir-build::bad-option"
	// CodeInternal is a failure inside the builder itself.
	CodeInternal = "kiln::ir-build::internal"
)

// none marks a slot that points at no node.
const none = ^uint32(0)

// builder carries the module being built and the running counters.
type builder struct {
	m   *ir.Module
	out diag.Sink
	src *source.Set

	files   []protoreflect.FileDescriptor
	fileIDs map[string]ir.FileID
	msgs    map[protoreflect.FullName]uint32
	enums   map[protoreflect.FullName]uint32
	exts    map[extKey]protoreflect.FieldDescriptor
	types   map[string]struct{} // resource types seen on a message, after its package

	// cur is the options message being read, and each is b.value, made
	// once so that reading one does not allocate.
	cur  reading
	each func(protoreflect.FieldDescriptor, protoreflect.Value) bool

	// path is the file being built, for diagnostics.
	path string
	// The next free index of each kind. dMsg and dEnum run ahead of nMsg
	// and nEnum: they number a file's types before its fields are built.
	nMsg, nField, nEnum, nValue, nService, nMethod, nExt uint32
	dMsg, dEnum                                          uint32

	// nestedAt maps the index of a nested message in its parent's
	// descriptor to its index in the module, or none for a map entry.
	// The slots of message i are nestedAt[nestedStart[i]:nestedStart[i+1]].
	nestedAt    []uint32
	nestedStart []uint32
	nNested     uint32
	// defAt maps the n-th resource_definition of the file being built to
	// its index in the module, or none when it was dropped.
	defAt []uint32
	// shadowed has bit i set when the number of typedExts[i] belongs to
	// some other extension in this module.
	shadowed uint32

	arena
}

// Module builds the level 1 IR of files and of every file they import.
//
// The files of the result are ordered by how long their longest chain of
// imports is, then by path, so an import always comes before its importer
// and the order does not depend on the order of files. A file that is
// given twice, or imported by several files, is stored once.
//
// Spans are set for the files that sources holds; the others get zero
// spans. sources may be nil. Anything the builder cannot resolve or
// cannot hold is reported to out as an error with a code that starts
// with "kiln::ir-build::". Module never returns nil.
func Module(files []protoreflect.FileDescriptor, sources *source.Set, out diag.Sink) (m *ir.Module) {
	if out == nil {
		out = diag.Discard
	}
	b := &builder{m: &ir.Module{Sources: sources}, out: out, src: sources}
	m, b.each = b.m, b.value
	defer func() {
		if r := recover(); r != nil {
			b.errorf(CodeInternal, "building the IR failed: %v", r)
		}
	}()
	b.order(files)
	b.count()
	for i, fd := range b.files {
		b.file(ir.FileID(i), fd)
	}
	b.late()
	return m
}

// errorf reports one error about the file being built.
func (b *builder) errorf(code, format string, args ...any) {
	b.out.Report(diag.Diagnostic{
		Code:     code,
		Severity: diag.Error,
		Span:     source.Span{File: b.path},
		Message:  fmt.Sprintf(format, args...),
	})
}
