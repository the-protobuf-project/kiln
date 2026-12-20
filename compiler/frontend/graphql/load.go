package graphql

import (
	"cmp"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// file is one file of the schema.
type file struct {
	name string // how diagnostics and the graph call it
	defs []*definition
}

// inputs reads and parses the files that were asked for, and works out the
// package.
func (c *compiler) inputs() {
	var paths []string
	for _, p := range c.opts.Inputs {
		abs, err := filepath.Abs(p)
		if err != nil {
			c.rep.Errorf(CodeInput, source.Span{File: filepath.ToSlash(p)}, "cannot resolve path: %v", err)
			continue
		}
		if !slices.Contains(paths, abs) {
			paths = append(paths, abs)
		}
	}
	slices.Sort(paths)
	var roots []string
	for _, r := range c.opts.Roots {
		if abs, err := filepath.Abs(r); err == nil {
			roots = append(roots, abs)
		}
	}
	if len(roots) == 0 && len(paths) > 0 {
		roots = []string{lower.Common(paths)}
	}
	c.opts.Roots = roots
	if len(roots) > 0 {
		c.pkg = packageOf(roots[0])
	}
	c.scope = cmp.Or(c.opts.Package, c.pkg)
	for _, p := range paths {
		c.read(p)
	}
	slices.SortFunc(c.files, func(a, b *file) int { return cmp.Compare(a.name, b.name) })
}

// read reads and parses the file at abs.
func (c *compiler) read(abs string) {
	name := c.call(abs)
	data, replaced := c.opts.Replace[name]
	if !replaced {
		var err error
		if data, err = lower.Read(abs); err != nil {
			c.rep.Errorf(CodeInput, source.Span{File: name}, "cannot read %s: %v", name, err)
			return
		}
	}
	f := source.NewFile(name, data)
	f.Disk = abs
	c.set.Add(f)
	if !utf8.Valid(data) {
		c.rep.Errorf(CodeSyntax, source.Span{File: name}, "the file is not UTF-8 text")
		return
	}
	parseFn := parse
	if isIntrospection(name) {
		parseFn = introspect
	}
	defs, ok := parseFn(f, c.rep)
	if !ok {
		return
	}
	if len(defs) == 0 {
		c.rep.Errorf(CodeSyntax, source.Span{File: name}, "the file defines nothing, and the spec asks for one definition at least")
		return
	}
	c.files = append(c.files, &file{name: name, defs: defs})
}

// call returns the name of the file at abs: its path below the first root
// that it is in, or else how to get to it from the first one. Two files never
// have the same name.
func (c *compiler) call(abs string) string {
	free := func(name string) bool { return c.set.Get(name) == nil }
	for _, root := range c.opts.Roots {
		if rel, err := filepath.Rel(root, abs); err == nil && filepath.IsLocal(rel) && free(filepath.ToSlash(rel)) {
			return filepath.ToSlash(rel)
		}
	}
	if len(c.opts.Roots) > 0 {
		if rel, err := filepath.Rel(c.opts.Roots[0], abs); err == nil && free(filepath.ToSlash(rel)) {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(abs)
}

// Package returns the package of the schema in m, of which roots are the
// files that were asked for, for Options.Package. It is "" when there is none.
func Package(m *ir.Module, roots []ir.FileID) string {
	for _, id := range roots {
		if f := &m.Files[id]; f.Syntax == Syntax {
			return f.Package
		}
	}
	return ""
}

// packageOf returns the package of a schema in the directory dir: its name
// in lower_snake_case, or graphql when it has no letter or digit. GraphQL has
// no packages, and the directory is what tells one schema from another.
func packageOf(dir string) string {
	base := filepath.Base(dir)
	if !lower.Legible(base) {
		return "graphql"
	}
	return lower.Snake(base)
}
