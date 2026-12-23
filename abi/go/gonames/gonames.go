// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package gonames gives the Go names that protoc-gen-go writes: the import
// path and the package of each file, and the identifier of each message,
// enum, enum value, field, oneof, extension, service and method. A plugin
// whose output refers to the code of protoc-gen-go needs exactly these, and
// gets them here without linking google.golang.org/protobuf/compiler/protogen:
//
//	names, err := gonames.New(g.Request)
//	if err != nil {
//		return err
//	}
//	book := names.Message(md) // {"example.com/library/v1", "Book"}
//
// It reads what protoc-gen-go reads: the go_package option of a file, and the
// parameters M<file>=<import path>[;<package>], module= and paths=. The names
// are those of protoc-gen-go v1.36; a test compares them with protogen's on
// the cases in abi/testdata/gonames.
package gonames

import (
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/pluginpb"
)

// Ident is a Go identifier and the import path of its package.
type Ident struct {
	ImportPath string
	Name       string
}

// String returns the identifier as "path".Name.
func (i Ident) String() string { return strconv.Quote(i.ImportPath) + "." + i.Name }

// File is what protoc-gen-go decides for one .proto file.
type File struct {
	// ImportPath is the import path of its Go package.
	ImportPath string
	// PackageName is the name of its Go package.
	PackageName string
	// FilenamePrefix is the name of its generated files without their ending:
	// protoc-gen-go writes FilenamePrefix + ".pb.go". With paths=import it
	// starts with ImportPath; give the whole name to Names.Output, which
	// takes module= off.
	FilenamePrefix string
	// Descriptor is the variable that holds its descriptor, such as
	// File_library_v1_book_proto.
	Descriptor Ident
}

// Names holds the Go names of one request. It is not for use by several
// goroutines at once.
type Names struct {
	module  string
	files   map[string]File
	members map[protoreflect.FullName]*members
}

// New reads the parameter and the files of req. Like protoc-gen-go, it
// fails when a file to generate, or a file one of them imports, has no Go
// import path, when an import path has neither a dot nor a slash, when two
// files of one import path name different packages, and when the parameter
// asks for what cannot be; the errors have the texts of protoc-gen-go.
func New(req *pluginpb.CodeGeneratorRequest) (*Names, error) {
	p, err := parse(req.GetParameter())
	if err != nil {
		return nil, err
	}
	files, err := p.resolve(req)
	if err != nil {
		return nil, err
	}
	return &Names{module: p.module, files: files, members: map[protoreflect.FullName]*members{}}, nil
}

// File returns what holds for the file at path, and false for a file that
// is neither a file to generate nor imported by one, in any number of steps.
func (n *Names) File(path string) (File, bool) {
	f, ok := n.files[path]
	return f, ok
}

// Output returns the name to write a generated file under, given its name
// as FilenamePrefix starts it: with module=, the module and a slash are
// taken off, and a name outside the module is an error.
func (n *Names) Output(name string) (string, error) {
	if n.module == "" {
		return name, nil
	}
	rest, ok := strings.CutPrefix(name, n.module+"/")
	if !ok {
		return "", fmt.Errorf("%s: the generated file is not in the module %q of module=", name, n.module)
	}
	return rest, nil
}

// ident returns name in the Go package of the file that d is in.
func (n *Names) ident(d protoreflect.Descriptor, name string) Ident {
	return Ident{ImportPath: n.files[d.ParentFile().Path()].ImportPath, Name: name}
}
