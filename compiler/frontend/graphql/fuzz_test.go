package graphql

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// FuzzCompile feeds Compile broken schemas. It must never panic, and it must
// give a graph or an error.
func FuzzCompile(f *testing.F) {
	seeds, _ := filepath.Glob(filepath.Join("testdata", "*", "*.g*"))
	for _, path := range seeds {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte("type Query { a(x: [[Int]] = [[1], 2]): [[[String]]] }\nextend type Query { b: Query }"))
	f.Add([]byte("\"\"\"\n  a\n\"\"\" type A implements & B { x: Int } interface B { x: Int } union U = A"))
	f.Fuzz(func(t *testing.T, data []byte) {
		start := time.Now()
		res, diags, err := compileText(t, "schema.graphql", string(data))
		if took := time.Since(start); took > 10*time.Second {
			t.Fatalf("took %v", took)
		}
		if (err == nil) != (res.Module != nil) {
			t.Fatalf("err %v, module %v, %v", err, res.Module != nil, diags)
		}
	})
}
