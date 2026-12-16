package openapi

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// FuzzCompile feeds Compile broken documents, as YAML and as JSON. It must
// never panic, and it must give a graph or an error.
func FuzzCompile(f *testing.F) {
	seeds, _ := filepath.Glob(filepath.Join("testdata", "*", "api.*"))
	for _, path := range seeds {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte("openapi: 3.1.0\ninfo: {title: T}\ncomponents: {schemas: {A: &a {allOf: [*a]}}}\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, name := range []string{"api.yaml", "api.json"} {
			start := time.Now()
			res, diags, err := compileText(t, name, string(data))
			if took := time.Since(start); took > 10*time.Second {
				t.Fatalf("%s took %v", name, took)
			}
			if (err == nil) != (res.Module != nil) {
				t.Fatalf("%s: err %v, module %v, %v", name, err, res.Module != nil, diags)
			}
		}
	})
}
