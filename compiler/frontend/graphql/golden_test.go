package graphql_test

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/graphql"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// compile compiles the schema files of dir together, and returns the result,
// the diagnostics and the error.
func compile(t *testing.T, dir string) (*graphql.Result, []diag.Diagnostic, error) {
	t.Helper()
	var inputs []string
	for _, end := range []string{"*.graphql", "*.graphqls", "*.gql", "*.json"} {
		found, _ := filepath.Glob(filepath.Join(dir, end))
		inputs = append(inputs, found...)
	}
	if len(inputs) == 0 {
		t.Fatalf("%s has no input", dir)
	}
	var c diag.Collector
	res, err := graphql.Compile(context.Background(), graphql.Options{Inputs: inputs}, &c)
	if res == nil || res.Sources == nil {
		t.Fatal("Compile returned no result")
	}
	if res.Module != nil {
		var found diag.Collector
		if ir.Verify(res.Module, &found); len(found.All()) > 0 {
			t.Errorf("the graph is not well formed: %v", found.All())
		}
	}
	return res, c.All(), err
}

// describe returns the graph in its text form, and the diagnostics, one on
// each line.
func describe(res *graphql.Result, diags []diag.Diagnostic) string {
	var out strings.Builder
	if res.Module != nil {
		var roots []ir.FileID
		for _, name := range res.Files {
			if f, ok := res.Module.FileByPath(name); ok {
				roots = append(roots, ir.FileID(f.Index))
			}
		}
		out.WriteString(text.PrintFiles(res.Module, roots))
	}
	out.WriteString("---\n")
	for _, d := range diags {
		fmt.Fprintf(&out, "%s-%d:%d %s %s: %s\n", d.Span, d.Span.End.Line, d.Span.End.Col, d.Severity, d.Code, d.Message)
		for _, n := range d.Notes {
			fmt.Fprintf(&out, "  note: %s\n", n)
		}
	}
	return out.String()
}

// TestGolden compiles each directory of testdata and compares the graph and
// the diagnostics with its want.txt. Run with -update to rewrite those.
func TestGolden(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("testdata", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() || filepath.Base(dir) == "fuzz" || filepath.Base(dir) == "large" {
			continue
		}
		t.Run(filepath.Base(dir), func(t *testing.T) {
			res, diags, _ := compile(t, dir)
			got := describe(res, diags)
			again, more, _ := compile(t, dir)
			if describe(again, more) != got {
				t.Error("a second run gave another result")
			}
			path := filepath.Join(dir, "want.txt")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
