package graphql_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// TestImports checks that a file imports every file that stores what its
// messages and services refer to, also when an extension in another file
// adds the field or the method that refers to it.
func TestImports(t *testing.T) {
	for _, dir := range []string{"extend", "split", "shop", "large"} {
		res, diags, err := compile(t, filepath.Join("testdata", dir))
		if err != nil {
			t.Fatal(dir, err, diags)
		}
		m := res.Module
		home := map[ir.Ref]ir.FileID{}
		var place func(id ir.FileID, i uint32)
		place = func(id ir.FileID, i uint32) {
			home[ir.Ref{Kind: ir.KindMessage, Index: i}] = id
			for _, n := range m.Messages[i].Nested {
				place(id, n)
			}
			for _, e := range m.Messages[i].Enums {
				home[ir.Ref{Kind: ir.KindEnum, Index: e}] = id
			}
		}
		for id := range m.Files {
			for _, i := range m.Files[id].Messages {
				place(ir.FileID(id), i)
			}
			for _, e := range m.Files[id].Enums {
				home[ir.Ref{Kind: ir.KindEnum, Index: e}] = ir.FileID(id)
			}
		}
		check := func(from ir.FileID, to ir.Ref, what string) {
			if to.Kind != ir.KindMessage && to.Kind != ir.KindEnum {
				return
			}
			if at := home[to]; at != from && !slices.Contains(m.Files[from].Imports, at) {
				t.Errorf("%s: %s in %s refers to %s, which %s does not import", dir, what, m.Files[from].Name, m.Files[at].Name, m.Files[from].Name)
			}
		}
		for i := range m.Messages {
			from := home[ir.Ref{Kind: ir.KindMessage, Index: uint32(i)}]
			for j := m.Messages[i].Fields.Start; j < m.Messages[i].Fields.Start+m.Messages[i].Fields.Len; j++ {
				check(from, m.Fields[j].Type.Ref, m.Fields[j].Name)
			}
		}
		for id := range m.Files {
			for _, s := range m.Files[id].Services {
				r := m.Services[s].Methods
				for j := r.Start; j < r.Start+r.Len; j++ {
					check(ir.FileID(id), m.Methods[j].Input, m.Methods[j].Name)
					check(ir.FileID(id), m.Methods[j].Output, m.Methods[j].Name)
				}
			}
		}
	}
}
