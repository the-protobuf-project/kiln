package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// helloResult is the smallest introspection result.
const helloResult = `{"__schema":{"queryType":{"name":"Query"},"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"hello","args":[],"type":{"kind":"SCALAR","name":"String","ofType":null}}]}],"directives":[]}}`

// petsJSON is a small OpenAPI document in JSON.
const petsJSON = `{"openapi":"3.0.3","info":{"title":"Pets","version":"1"},"paths":{"/pets":{"get":{"operationId":"listPets","responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"object","properties":{"data":{"type":"string"}}}}}}}}}}}`

func TestIntrospectionFrontEnd(t *testing.T) {
	for _, tc := range []struct{ name, doc, want string }{
		{"top level", helloResult, "GraphQL schemas"},
		{"in data", `{"data":` + helloResult[:len(helloResult)-1] + `}}`, "GraphQL schemas"},
		{"data first", `{"extensions":{"a":[1,2]},"data":{"__schema":{}}}`, "GraphQL schemas"},
		{"openapi", petsJSON, "OpenAPI documents"},
		{"openapi with data", `{"data":{"hero":1},"openapi":"3.0.0"}`, "OpenAPI documents"},
		{"swagger", `{"swagger":"2.0","__schema":1}`, "OpenAPI documents"},
		{"data without schema", `{"data":{"hero":{}}}`, "OpenAPI documents"},
		{"data is a list", `{"data":[1],"x":{}}`, "OpenAPI documents"},
		{"schema deeper", `{"a":{"__schema":{}}}`, "OpenAPI documents"},
		{"array", `[{"__schema":{}}]`, "OpenAPI documents"},
		{"empty", "", "OpenAPI documents"},
		{"broken", `{"data":{"__sch`, "OpenAPI documents"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "schema.json")
			if err := os.WriteFile(path, []byte(tc.doc), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := frontEndOf(path).name; got != tc.want {
				t.Errorf("front end %q, want %q", got, tc.want)
			}
		})
	}
	if got := frontEndOf(filepath.Join(t.TempDir(), "none.json")).name; got != "OpenAPI documents" {
		t.Errorf("a missing file is read by %q", got)
	}
	dir := filepath.Join(t.TempDir(), "d.json")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := frontEndOf(dir).name; got != "protos" {
		t.Errorf("a directory is read by %q", got)
	}
}

// loadDoc compiles the file called name that holds doc, and returns the graph as
// text and the codes of the diagnostics.
func loadDoc(t *testing.T, name, doc string) (string, []string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	var c diag.Collector
	res, _ := Load(context.Background(), Options{Inputs: []string{path}}, &c)
	var codes []string
	for _, d := range c.All() {
		codes = append(codes, d.Code)
	}
	if res.Module == nil {
		return "", codes
	}
	return text.PrintFiles(res.Module, []ir.FileID{res.Roots[0]}), codes
}

func TestLoadIntrospection(t *testing.T) {
	graph, codes := loadDoc(t, "schema.json", helloResult)
	if !strings.Contains(graph, "QueryService") || !strings.Contains(graph, "method Hello") || len(codes) != 0 {
		t.Errorf("codes %v, graph:\n%s", codes, graph)
	}
}

func TestLoadOpenAPIJSON(t *testing.T) {
	graph, codes := loadDoc(t, "pets.json", petsJSON)
	if !strings.Contains(graph, "ListPets") || strings.Contains(graph, "syntax graphql") {
		t.Errorf("codes %v, graph:\n%s", codes, graph)
	}
	_, codes = loadDoc(t, "other.json", `{"title":"no"}`)
	if len(codes) != 1 || codes[0] != "openapi::version" {
		t.Errorf("a JSON file that is neither gave %v", codes)
	}
}
