// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// params is what the parameter says about Go names.
type params struct {
	module         string
	sourceRelative bool
	// importPaths and packages are those of the M parameters, by file.
	importPaths, packages map[string]string
}

// parse reads the parameters that protoc-gen-go knows, refuses the values
// that it refuses, and skips the rest, which are the plugin's own.
func parse(parameter string) (*params, error) {
	p := &params{importPaths: map[string]string{}, packages: map[string]string{}}
	for param := range strings.SplitSeq(parameter, ",") {
		key, value, _ := strings.Cut(param, "=")
		switch {
		case key == "module":
			p.module = value
		case key == "paths" && value == "import":
			p.sourceRelative = false
		case key == "paths" && value == "source_relative":
			p.sourceRelative = true
		case key == "paths":
			return nil, fmt.Errorf(`unknown path type %q: want "import" or "source_relative"`, value)
		case key == "annotate_code":
			if err := checkAnnotate(key, value); err != nil {
				return nil, err
			}
		case key == "default_api_level":
			if err := checkAPILevel(key, value); err != nil {
				return nil, err
			}
		case strings.HasPrefix(key, "M"):
			importPath, pkg := split(value)
			if pkg != "" {
				p.packages[key[1:]] = pkg
			}
			if importPath != "" {
				p.importPaths[key[1:]] = importPath
			}
		case strings.HasPrefix(key, "apilevelM"):
			if err := checkAPILevel(key, value); err != nil {
				return nil, err
			}
		}
	}
	if p.module != "" && p.sourceRelative {
		return nil, fmt.Errorf("cannot use module= with paths=source_relative")
	}
	return p, nil
}

// split cuts "path;name", as in go_package, into the two. name is "" when
// there is no semicolon.
func split(s string) (importPath, name string) {
	importPath, name, _ = strings.Cut(s, ";")
	return importPath, name
}

// resolve returns the Go package of each file to generate and of each file
// they import. An M parameter comes before go_package.
func (p *params) resolve(req *pluginpb.CodeGeneratorRequest) (map[string]File, error) {
	out := map[string]File{}
	for _, f := range needed(req) {
		name := f.GetName()
		own, ownName := split(f.GetOptions().GetGoPackage())
		importPath, pkg := p.importPaths[name], p.packages[name]
		if importPath == "" {
			importPath = own
		}
		if pkg == "" {
			pkg = ownName
		}
		switch {
		case importPath == "":
			return nil, noImportPath(name)
		case !strings.ContainsAny(importPath, "./"):
			return nil, badImportPath(importPath, name)
		case pkg == "":
			// The name comes from go_package when that has a path, also
			// when an M parameter gives another path.
			if own == "" {
				own = importPath
			}
			pkg = Sanitized(path.Base(own))
		}
		prefix := name
		if ext := path.Ext(prefix); ext == ".proto" || ext == ".protodevel" {
			prefix = strings.TrimSuffix(prefix, ext)
		}
		if !p.sourceRelative {
			prefix = path.Join(importPath, path.Base(prefix))
		}
		out[name] = File{
			ImportPath: importPath, PackageName: pkg, FilenamePrefix: prefix,
			Descriptor: Ident{ImportPath: importPath, Name: "File_" + Sanitized(name)},
		}
	}
	return out, consistent(out)
}

// consistent reports the first two files of one import path that name
// different packages.
func consistent(files map[string]File) error {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	first := map[string]string{}
	for _, name := range names {
		f := files[name]
		was, seen := first[f.ImportPath]
		if !seen {
			first[f.ImportPath] = name
		} else if a := files[was].PackageName; a != f.PackageName {
			return fmt.Errorf("Go package %q has inconsistent names %v (%v) and %v (%v)", f.ImportPath, a, was, f.PackageName, name)
		}
	}
	return nil
}

// needed returns the files to generate and, before each, the files it
// imports. A file that is imported only for its options is not one of them.
// With no file to generate, it is every file.
func needed(req *pluginpb.CodeGeneratorRequest) []*descriptorpb.FileDescriptorProto {
	if len(req.GetFileToGenerate()) == 0 {
		return req.GetProtoFile()
	}
	byName := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range req.GetProtoFile() {
		byName[f.GetName()] = f
	}
	var out []*descriptorpb.FileDescriptorProto
	seen := map[string]bool{}
	var add func(name string)
	add = func(name string) {
		f := byName[name]
		if f == nil || seen[name] {
			return
		}
		seen[name] = true
		for _, dep := range f.GetDependency() {
			add(dep)
		}
		out = append(out, f)
	}
	for _, name := range req.GetFileToGenerate() {
		add(name)
	}
	return out
}
