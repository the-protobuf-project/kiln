package fact

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

const fixture = `file lib.proto
  package lib
  message lib.Book
    field name 1 string
    field secret 2 string
      option debug_redact 16 01
    field author 3 .lib.Author
  message lib.Author
    field books 1 .lib.Book card=repeated
  message lib.Shelf
    field label 1 string
  service lib.Library
    method GetBook
      option test.read_only 50001 01
      input .lib.Book
      output .lib.Book
    method DeleteBook
      option test.read_only 50001 01
      input .lib.Book
      output .lib.Book
    method ListBooks
      input .lib.Book
      output .lib.Book
`

// load parses the fixture and returns a table over it.
func load(t *testing.T, edition int) (*Table, *ir.Module, *diag.Collector) {
	t.Helper()
	var c diag.Collector
	m := text.Parse("fixture", []byte(fixture), &c)
	if m == nil {
		t.Fatalf("fixture does not parse: %v", c.All())
	}
	return NewTable(m, &c, edition), m, &c
}

// ref finds a node of the fixture by name.
func ref(t *testing.T, m *ir.Module, name string) ir.Ref {
	t.Helper()
	r, ok := m.Lookup(name)
	if !ok {
		t.Fatalf("no node %q", name)
	}
	return r
}

// option reports whether the node at r has the named option.
func option(m *ir.Module, r ir.Ref, name string) bool {
	for _, o := range m.Node(r).Options {
		if o.Name == name {
			return true
		}
	}
	return false
}

// readOnly is derived from the method's name and may be annotated.
var readOnly = &Key[bool]{
	ID: "test.read_only", Kind: ir.KindMethod,
	Annotation: func(m *ir.Module, r ir.Ref) (bool, source.Span, bool) {
		return true, source.Span{File: "lib.proto"}, option(m, r, "test.read_only")
	},
	Rules: []Rule[bool]{{ID: "test/get-or-list", Derive: func(q *Query, r ir.Ref) (bool, bool) {
		short := q.Module().Node(r).Short()
		return short[:3] == "Get" || short[:4] == "List", true
	}}},
}

func TestSteps(t *testing.T) {
	table, m, c := load(t, 0)
	q := table.Query()
	get, del, list := ref(t, m, "lib.Library.GetBook"), ref(t, m, "lib.Library.DeleteBook"), ref(t, m, "lib.Library.ListBooks")

	if v := Get(q, readOnly, list); !v.V || v.Source != Derived || v.Rule != "test/get-or-list" {
		t.Errorf("derived: %+v", v)
	}
	if v := Get(q, readOnly, get); !v.V || v.Source != Annotation || !v.Redundant || v.Span.File != "lib.proto" {
		t.Errorf("annotation that restates the rule: %+v", v)
	}
	if v := Get(q, readOnly, del); !v.V || v.Source != Annotation || v.Redundant {
		t.Errorf("annotation that differs from the rule: %+v", v)
	}
	line := source.Span{File: "kiln.yaml", Start: source.Pos{Line: 4, Col: 1}}
	if _, shadowed := table.Override("test.read_only", get, false, line); shadowed {
		t.Error("the first override shadows nothing")
	}
	if prev, shadowed := table.Override("test.read_only", get, false, line); !shadowed || prev != line {
		t.Error("the second override does not report the first")
	}
	if v := Get(q, readOnly, get); v.V || v.Source != Overlay || v.Span != line {
		t.Errorf("overlay: %+v", v)
	}
	plain := &Key[int]{ID: "test.plain", Default: 7}
	if v := Get(q, plain, get); v.V != 7 || v.Source != Default || !v.Ok() {
		t.Errorf("default: %+v", v)
	}
	if all := c.All(); len(all) != 0 {
		t.Errorf("unexpected diagnostics: %v", all)
	}
}

func TestProblems(t *testing.T) {
	table, m, c := load(t, 0)
	q := table.Query()
	book, get := ref(t, m, "lib.Book"), ref(t, m, "lib.Library.GetBook")

	needed := &Key[int]{ID: "test.max", Kind: ir.KindMessage, Required: true, Help: "add a bound"}
	if v := Get(q, needed, book); v.Ok() {
		t.Errorf("a required key with no answer has a value: %+v", v)
	}
	Get(q, needed, book) // cached: reported once
	Get(q, readOnly, book)
	table.Override("test.read_only", get, "yes", source.Span{File: "kiln.yaml"})
	if v := Get(q, readOnly, get); v.Source != Annotation {
		t.Errorf("a mistyped overlay was used: %+v", v)
	}
	got := map[string]diag.Diagnostic{}
	for _, d := range c.All() {
		got[d.Code] = d
	}
	if len(c.All()) != 3 || len(got) != 3 {
		t.Fatalf("want one each of type, kind and missing, got %v", c.All())
	}
	for _, code := range []string{CodeType, CodeKind, CodeMissing} {
		if _, ok := got[code]; !ok {
			t.Errorf("no %s reported", code)
		}
	}
	if got[CodeMissing].Help != "add a bound" {
		t.Errorf("help = %q", got[CodeMissing].Help)
	}
}

func TestEditions(t *testing.T) {
	versioned := &Key[string]{ID: "test.v", Rules: []Rule[string]{
		{ID: "old", Edition: 2026, Derive: func(*Query, ir.Ref) (string, bool) { return "old", true }},
		{ID: "new", Edition: 2027, Derive: func(*Query, ir.Ref) (string, bool) { return "new", true }},
	}}
	for edition, want := range map[int]string{0: "new", 2027: "new", 2026: "old", 2025: ""} {
		table, m, _ := load(t, edition)
		if v := Get(table.Query(), versioned, ref(t, m, "lib.Book")); v.V != want || v.Rule != want {
			t.Errorf("edition %d: %+v, want %q", edition, v, want)
		}
	}
}
