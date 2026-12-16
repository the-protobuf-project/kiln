package aip

import (
	"os"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// fixture is testdata/library.kiln with a table over it.
type fixture struct {
	t     *testing.T
	m     *ir.Module
	table *fact.Table
	q     *fact.Query
	diags *diag.Collector
}

// load parses the fixture and returns a table of the given edition over it
// with every key registered.
func load(t *testing.T, edition int) *fixture {
	t.Helper()
	data, err := os.ReadFile("testdata/library.kiln")
	if err != nil {
		t.Fatal(err)
	}
	c := &diag.Collector{}
	m := text.Parse("library.kiln", data, c)
	if m == nil {
		t.Fatalf("fixture does not parse: %v", c.All())
	}
	if ir.Verify(m, c); len(c.All()) != 0 {
		t.Fatalf("fixture is not well formed: %v", c.All())
	}
	table := fact.NewTable(m, c, edition)
	Register(table)
	return &fixture{t: t, m: m, table: table, q: table.Query(), diags: c}
}

// ref finds a message, field, service or method of the fixture by its name
// without the "lib." prefix.
func (f *fixture) ref(name string) ir.Ref {
	f.t.Helper()
	r, ok := f.m.Lookup("lib." + name)
	if !ok {
		f.t.Fatalf("no node lib.%s", name)
	}
	return r
}

// resource finds a resource of the fixture by the last part of its type.
// "" gives the zero Ref.
func (f *fixture) resource(name string) ir.Ref {
	f.t.Helper()
	if name == "" {
		return ir.Ref{}
	}
	r, ok := f.m.Resource("lib.example.com/" + name)
	if !ok {
		f.t.Fatalf("no resource %s", name)
	}
	return r
}

// clean fails the test when the table reported anything.
func (f *fixture) clean() {
	f.t.Helper()
	if all := f.diags.All(); len(all) != 0 {
		f.t.Errorf("unexpected diagnostics: %v", all)
	}
}
