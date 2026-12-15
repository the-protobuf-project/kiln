package repocheck

import (
	"bytes"
	"go/ast"
	"go/parser"
	"os"
	"path"
	"strconv"
	"strings"
)

// file checks one Go file. filename is where to read it; rel is its path
// from the root, which is also how problems name it.
func (c *checker) file(filename, rel string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	f, err := parser.ParseFile(c.fset, rel, data, parser.ParseComments)
	if err != nil {
		c.add(rel, 0, "parse", "%v", err)
		return nil
	}
	dir := path.Dir(rel)
	if dir == "." {
		dir = ""
	}
	c.imports(f, rel, dir)
	if ast.IsGenerated(f) {
		return nil
	}
	if n := lineCount(data); n > MaxLines {
		c.add(rel, 0, "file-length", "file has %d lines; the limit is %d", n, MaxLines)
	}
	if strings.HasSuffix(rel, "_test.go") {
		return nil
	}
	p := c.pkgs[dir]
	if p == nil {
		p = &pkgInfo{first: rel}
		c.pkgs[dir] = p
	}
	if f.Doc != nil {
		p.hasDoc = true
	}
	c.docs(f, rel)
	return nil
}

// lineCount returns the number of lines in data. A last line with no
// newline still counts.
func lineCount(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// imports checks every import of f that names a package of this module
// against the layer table.
func (c *checker) imports(f *ast.File, rel, dir string) {
	for _, spec := range f.Imports {
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		to, ok := c.local(target)
		if !ok {
			continue
		}
		if msg := importProblem(dir, to); msg != "" {
			c.add(rel, c.fset.Position(spec.Pos()).Line, "import-layer", "%s", msg)
		}
	}
}

// local returns the path of an import below the module root, and whether
// the import belongs to this module at all.
func (c *checker) local(target string) (string, bool) {
	if target == c.module {
		return "", true
	}
	return strings.CutPrefix(target, c.module+"/")
}
