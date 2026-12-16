package openapi

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// doc is one file that was read.
type doc struct {
	name string // how diagnostics and the graph call it
	abs  string
	root *node
	// whole says the file is an OpenAPI document, and not only a part that
	// others refer to.
	whole bool
	// asked says the file was asked for, or is part of a document that was.
	asked bool
	// edition is the version of OpenAPI without its last number, pkg the
	// package, and scope the one that declarations are named in, which is
	// the same unless Options.Packages has another. A part has those of the
	// document that was the first to refer to it.
	edition, pkg, scope string
	// refs lists the files this one refers to, in the order found.
	refs []*doc
}

// inputs reads the documents that were asked for, sorted by name.
func (c *compiler) inputs() []*doc {
	var paths []string
	for _, p := range c.opts.Inputs {
		abs, err := filepath.Abs(p)
		if err != nil {
			c.rep.errorf(CodeInput, source.Span{File: filepath.ToSlash(p)}, "cannot resolve path: %v", err)
			continue
		}
		paths = append(paths, abs)
	}
	sort.Strings(paths)
	var roots []string
	for _, r := range c.opts.Roots {
		if abs, err := filepath.Abs(r); err == nil {
			roots = append(roots, abs)
		}
	}
	if len(roots) == 0 && len(paths) > 0 {
		roots = []string{common(paths)}
	}
	c.opts.Roots = roots
	for _, p := range paths {
		c.load(p, nil, source.Span{File: c.call(p)})
	}
	var out []*doc
	for _, d := range c.order {
		if d.asked {
			out = append(out, d)
		}
	}
	return out
}

// common returns the deepest directory that all paths are in.
func common(paths []string) string {
	dir := filepath.Dir(paths[0])
	for _, p := range paths[1:] {
		for dir != filepath.Dir(dir) && !within(dir, p) {
			dir = filepath.Dir(dir)
		}
	}
	return dir
}

// within reports whether path is in dir.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

// call returns the name of the file at abs: its path below the first root that
// it is in, or else how to get to it from the first one. Two files never have
// the same name.
func (c *compiler) call(abs string) string {
	free := func(name string) bool { return c.byName[name] == nil || c.byName[name].abs == abs }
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

// load reads the file at abs, once. from is the file that refers to it at the
// place at, or nil for an input. It returns nil when the file cannot be read,
// which has then been reported.
func (c *compiler) load(abs string, from *doc, at source.Span) *doc {
	if d, done := c.docs[abs]; done {
		return d
	}
	c.docs[abs] = nil
	name := c.call(abs)
	data, replaced := c.opts.Replace[name]
	if !replaced {
		var err error
		if data, err = read(abs); err != nil {
			c.rep.errorf(CodeInput, at, "cannot read %s: %v", name, err)
			return nil
		}
	}
	f := source.NewFile(name, data)
	f.Disk = abs
	c.set.Add(f)
	d := &doc{name: name, abs: abs, asked: from == nil || from.asked}
	if strings.EqualFold(filepath.Ext(abs), ".json") {
		d.root = readJSON(f, c.rep)
	} else {
		d.root = readYAML(f, c.rep)
	}
	if d.root == nil || !c.head(d, from) {
		return nil
	}
	c.docs[abs], c.byName[name] = d, d
	c.order = append(c.order, d)
	return d
}

// read returns the content of a regular file. A document can name any path,
// and reading a device might never end.
func read(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		err = fs.ErrInvalid
	}
	if err != nil {
		return nil, unwrap(err)
	}
	data, err := os.ReadFile(path)
	return data, unwrap(err)
}

// unwrap strips the operation and path from a file system error, since the
// diagnostic already names the file.
func unwrap(err error) error {
	if pe, ok := err.(*fs.PathError); ok {
		return pe.Err
	}
	return err
}

// own returns the names of the files that were asked for, sorted.
func (c *compiler) own() []string {
	var out []string
	for _, d := range c.order {
		if d.asked {
			out = append(out, d.name)
		}
	}
	sort.Strings(out)
	return out
}
