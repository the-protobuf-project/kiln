package overlay

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

const fixture = `file lib.proto
  package acme.library.v1
  message acme.library.v1.Book
    resource library.acme.com/Book
      pattern books/{book}
    field name 1 string
  message acme.library.v1.Shelf
    field name 1 string
  service acme.library.v1.LibraryService
    method GetBook
      input .acme.library.v1.Book
      output .acme.library.v1.Book
    method GetShelf
      input .acme.library.v1.Shelf
      output .acme.library.v1.Shelf
    method DeleteBook
      input .acme.library.v1.Book
      output .acme.library.v1.Book
`

var (
	readOnly = &fact.Key[bool]{ID: "test.read_only", Kind: ir.KindMethod}
	stored   = &fact.Key[bool]{ID: "test.stored", Kind: ir.KindMessage}
	size     = &fact.Key[int32]{ID: "test.size", Kind: ir.KindMessage}
	owner    = &fact.Key[ir.Ref]{ID: "test.owner", Kind: ir.KindMethod}
	note     = &fact.Key[string]{ID: "test.note"}
)

// load returns a table over the fixture with the test keys registered.
func load(t *testing.T) (*fact.Table, *ir.Module, *diag.Collector) {
	t.Helper()
	var c diag.Collector
	m := text.Parse("fixture", []byte(fixture), &c)
	if m == nil {
		t.Fatalf("fixture does not parse: %v", c.All())
	}
	table := fact.NewTable(m, &c, 0)
	table.Register(readOnly, stored, size, owner, note)
	return table, m, &c
}

// at returns a span on a line of kiln.yaml.
func at(line int) source.Span {
	return source.Span{File: "kiln.yaml", Start: source.Pos{Line: line, Col: 1}}
}

func TestSelect(t *testing.T) {
	_, m, _ := load(t)
	cases := []struct {
		selector string
		kind     ir.Kind
		want     int
	}{
		{"acme.library.v1.LibraryService.Get*", ir.KindMethod, 2},
		{"acme.library.v1.LibraryService.*", ir.KindMethod, 3},
		{"acme.**", ir.KindMethod, 3},
		{"**.DeleteBook", ir.KindMethod, 1},
		{"acme.library.v1.*", ir.KindMessage, 2},
		{"acme.*", ir.KindMessage, 0},
		{"acme.**", ir.KindInvalid, 8},
		{"library.acme.com/Book", ir.KindResource, 1},
		{"library.acme.com/Book", ir.KindMessage, 1},
		{"library.acme.com/Book", ir.KindMethod, 0},
		{"library.acme.com/Shelf", ir.KindMessage, 0},
		{"*.proto", ir.KindFile, 1},
	}
	for _, tc := range cases {
		if got := Select(m, tc.selector, tc.kind); len(got) != tc.want {
			t.Errorf("Select(%q, %s) = %d nodes, want %d", tc.selector, tc.kind, len(got), tc.want)
		}
	}
}

func TestApply(t *testing.T) {
	table, m, c := load(t)
	Apply(table, []Rule{
		{Match: "acme.library.v1.LibraryService.Get*", Key: "test.read_only", Value: true, Span: at(3)},
		{Match: "library.acme.com/Book", Key: "test.stored", Value: true, Span: at(5)},
		{Match: "library.acme.com/Book", Key: "test.size", Value: 64, Span: at(6)},
		{Match: "**.GetBook", Key: "test.owner", Value: "acme.library.v1.Book", Span: at(7)},
		{Match: "**.Book", Key: "test.note", Value: "kept", Span: at(8)},
	}, c)
	if all := c.All(); len(all) != 0 {
		t.Fatalf("unexpected diagnostics: %v", all)
	}
	q := table.Query()
	get, _ := m.Lookup("acme.library.v1.LibraryService.GetBook")
	del, _ := m.Lookup("acme.library.v1.LibraryService.DeleteBook")
	book, _ := m.Lookup("acme.library.v1.Book")
	if v := fact.Get(q, readOnly, get); !v.V || v.Source != fact.Overlay || v.Span != at(3) {
		t.Errorf("read_only of GetBook = %+v", v)
	}
	if v := fact.Get(q, readOnly, del); v.V || v.Source != fact.Default {
		t.Errorf("read_only of DeleteBook = %+v", v)
	}
	if v := fact.Get(q, size, book); v.V != 64 || v.Source != fact.Overlay {
		t.Errorf("an int from YAML should become the key's int32: %+v", v)
	}
	if v := fact.Get(q, owner, get); v.V != book {
		t.Errorf("a node name should become a reference: %+v", v)
	}
	if v := fact.Get(q, note, book); v.V != "kept" {
		t.Errorf("a fact about any kind: %+v", v)
	}
}

func TestApplyProblems(t *testing.T) {
	table, _, c := load(t)
	Apply(table, []Rule{
		{Match: "**.GetBook", Key: "test.read_only", Value: true, Span: at(3)},
		{Match: "**.Get*", Key: "test.read_only", Value: false, Span: at(5)},
		{Match: "**.GetBook", Key: "test.missing", Value: 1, Span: at(7)},
		{Match: "**.Nothing", MatchSpan: at(8), Key: "test.read_only", Value: true, Span: at(9)},
		{Match: "**.GetBook", Key: "test.read_only", Value: "yes", Span: at(11)},
		{Match: "**.GetBook", Key: "test.owner", Value: "acme.Nope", Span: at(13)},
	}, c)
	want := map[int]string{5: CodeShadowed, 7: CodeUnknownFact, 8: CodeNoMatch, 11: CodeBadValue, 13: CodeBadValue}
	all := c.All()
	if len(all) != len(want) {
		t.Fatalf("want %d diagnostics, got %v", len(want), all)
	}
	for _, d := range all {
		if want[d.Span.Start.Line] != d.Code {
			t.Errorf("line %d: %s, want %s", d.Span.Start.Line, d.Code, want[d.Span.Start.Line])
		}
	}
	if d := all[0]; d.Severity != diag.Note || len(d.Labels) != 1 || d.Labels[0].Span != at(3) {
		t.Errorf("the shadowed note should label the earlier line: %+v", d)
	}
	if d := all[1]; d.Help != "the facts of that owner are: test.note, test.owner, test.read_only, test.size, test.stored" {
		t.Errorf("help = %q", d.Help)
	}
}
