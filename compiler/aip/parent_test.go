package aip

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// TestParentByVariableNames checks which of two resources with a pattern of
// the same shape owns a third: the one that names its variables as the
// child does, wherever it is declared, and else the first declared.
func TestParentByVariableNames(t *testing.T) {
	const alias, dataset = "  resource x.example.com/Alias\n    pattern projects/{proj}/datasets/{alias}\n",
		"  resource x.example.com/Dataset\n    pattern projects/{project}/datasets/{dataset}\n"
	const other = "  resource x.example.com/Other\n    pattern projects/{p}/datasets/{d}\n"
	for _, tt := range []struct{ name, resources, want string }{
		{"the alias first", alias + dataset, "x.example.com/Dataset"},
		{"the dataset first", dataset + alias, "x.example.com/Dataset"},
		{"no names alike", alias + other, "x.example.com/Alias"},
		{"no names alike, the other way", other + alias, "x.example.com/Other"},
	} {
		src := "file x.proto\n  package x\n" + tt.resources +
			"  resource x.example.com/Table\n    pattern projects/{project}/datasets/{dataset}/tables/{table}\n"
		c := &diag.Collector{}
		m := text.Parse("x.kiln", []byte(src), c)
		if m == nil {
			t.Fatalf("%s: %v", tt.name, c.All())
		}
		table := fact.NewTable(m, c, 0)
		Register(table)
		child, _ := m.Resource("x.example.com/Table")
		want, _ := m.Resource(tt.want)
		if v := fact.Get(table.Query(), Parent, child); v.V != want {
			t.Errorf("%s: parent = %+v, want %s", tt.name, v.V, tt.want)
		}
		if v := fact.Get(table.Query(), Parents, child); len(v.V) != 1 || v.V[0] != want {
			t.Errorf("%s: parents = %+v, want %s", tt.name, v.V, tt.want)
		}
	}
}
