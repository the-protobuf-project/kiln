package repocheck

import (
	"go/ast"
	"go/token"
)

// docs reports every exported name in f that has no doc comment.
//
// A comment on a grouped declaration covers the names in the group, as it
// does in godoc. Methods are checked only when their receiver is exported.
// Struct fields and interface methods are not checked; the comment on the
// type is expected to explain them.
func (c *checker) docs(f *ast.File, rel string) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Doc == nil && d.Name.IsExported() && exportedReceiver(d) {
				c.missing(rel, d.Name)
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT || d.Doc != nil {
				continue
			}
			for _, spec := range d.Specs {
				c.spec(rel, spec)
			}
		}
	}
}

// spec reports the exported names of one type, const or var spec that has
// no doc comment of its own.
func (c *checker) spec(rel string, spec ast.Spec) {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		if s.Doc == nil && s.Name.IsExported() {
			c.missing(rel, s.Name)
		}
	case *ast.ValueSpec:
		if s.Doc != nil {
			return
		}
		for _, name := range s.Names {
			if name.IsExported() {
				c.missing(rel, name)
			}
		}
	}
}

// missing records a doc-comment problem for name.
func (c *checker) missing(rel string, name *ast.Ident) {
	c.add(rel, c.fset.Position(name.Pos()).Line, "doc-comment", "exported name %s has no doc comment", name.Name)
}

// exportedReceiver reports whether d is a plain function or a method on an
// exported type.
func exportedReceiver(d *ast.FuncDecl) bool {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return true
	}
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.IsExported()
		default:
			return true
		}
	}
}
