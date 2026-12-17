package protoc_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// checkRanges checks that the ranges of each file of c decode alone to what
// the whole graph and facts hold of that file.
func checkRanges(t *testing.T, c *pluginv1.Context, graph irv1.Document, facts factsv1.Document) {
	t.Helper()
	nodes := 0
	for _, f := range c.Files {
		r := f.GetIr()
		var one irv1.File
		if err := json.Unmarshal(c.Ir[r.Offset:r.Offset+r.Length], &one); err != nil || !reflect.DeepEqual(&one, graph.File(f.Path)) {
			t.Errorf("%s: the range of its graph gives %+v, %v", f.Path, one.Name, err)
		}
		var mine []factsv1.Node
		for _, r := range f.Facts {
			var part []factsv1.Node
			text := append(append([]byte("["), c.Facts[r.Offset:r.Offset+r.Length]...), ']')
			if err := json.Unmarshal(text, &part); err != nil {
				t.Fatalf("%s: a range of its facts does not decode: %v", f.Path, err)
			}
			mine = append(mine, part...)
		}
		var want []factsv1.Node
		for _, n := range facts.Nodes {
			if n.File == f.Path {
				want = append(want, n)
			}
		}
		if !reflect.DeepEqual(mine, want) {
			t.Errorf("%s: its ranges hold %d nodes, want %d", f.Path, len(mine), len(want))
		}
		nodes += len(mine)
	}
	if nodes != len(facts.Nodes) {
		t.Errorf("the ranges hold %d nodes of %d", nodes, len(facts.Nodes))
	}
}
