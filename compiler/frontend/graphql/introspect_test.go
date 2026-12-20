package graphql

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	irtext "github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// hello is the smallest introspection result, as the issue gives it.
const hello = `{"data":{"__schema":{"queryType":{"name":"Query"},"mutationType":null,"subscriptionType":null,"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"hello","args":[],"type":{"kind":"SCALAR","name":"String","ofType":null},"isDeprecated":false,"deprecationReason":null}],"inputFields":null,"interfaces":[],"enumValues":null,"possibleTypes":null},{"kind":"SCALAR","name":"String","fields":null,"inputFields":null,"interfaces":null,"enumValues":null,"possibleTypes":null}],"directives":[]}}}`

// graphText returns the graph of the only file of res, as text.
func graphText(res *Result) string {
	var roots []ir.FileID
	for _, name := range res.Files {
		if f, ok := res.Module.FileByPath(name); ok {
			roots = append(roots, ir.FileID(f.Index))
		}
	}
	return irtext.PrintFiles(res.Module, roots)
}

func TestIntrospectionHello(t *testing.T) {
	bare := strings.TrimSuffix(strings.TrimPrefix(hello, `{"data":`), "}")
	for name, doc := range map[string]string{"data": hello, "bare": bare, "bom": "\xef\xbb\xbf" + hello} {
		res, diags, err := compileText(t, "schema.json", doc)
		if err != nil {
			t.Fatalf("%s: %v %v", name, err, diags)
		}
		if got := graphText(res); !strings.Contains(got, "service in.QueryService") || !strings.Contains(got, "method Hello") {
			t.Errorf("%s: no QueryService.Hello in:\n%s", name, got)
		}
	}
}

// TestIntrospectionSameGraph checks that the result and the schema in
// testdata, which say the same, give the same graph.
func TestIntrospectionSameGraph(t *testing.T) {
	var graphs []string
	for _, name := range []string{"introspection/schema.json", "introspection_sdl/schema.graphql"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(t.TempDir(), "api")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, filepath.Base(name))
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		res, err := Compile(context.Background(), Options{Inputs: []string{path}}, diag.Discard)
		if err != nil {
			t.Fatal(err)
		}
		graphs = append(graphs, graphText(res))
	}
	if graphs[0] != strings.ReplaceAll(graphs[1], "schema.graphql", "schema.json") {
		t.Errorf("the graphs differ:\n%s\n---\n%s", graphs[0], graphs[1])
	}
}

// TestIntrospectionSpans checks that the name of every field points at the
// string in the JSON that holds it.
func TestIntrospectionSpans(t *testing.T) {
	data, _ := os.ReadFile("testdata/introspection/schema.json")
	res, diags, err := compileText(t, "schema.json", string(data))
	if err != nil {
		t.Fatalf("%v %v", err, diags)
	}
	src := res.Sources.Get("schema.json").Content
	checked := 0
	for i := range res.Module.Fields {
		f := &res.Module.Fields[i]
		if f.JSONName == "" {
			continue
		}
		if got := string(src[f.NameSpan.Start.Offset:f.NameSpan.End.Offset]); got != `"`+f.JSONName+`"` {
			t.Errorf("%s points at %s", f.JSONName, got)
		}
		checked++
	}
	if checked < 30 {
		t.Errorf("only %d fields checked", checked)
	}
}

// FuzzIntrospection feeds broken results to Compile. It must never panic.
func FuzzIntrospection(f *testing.F) {
	f.Add([]byte(hello))
	f.Add([]byte(`{"__schema":{"types":[{"kind":"LIST"}]}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		res, diags, err := compileText(t, "schema.json", string(data))
		if (err == nil) != (res.Module != nil) {
			t.Fatalf("err %v, module %v, %v", err, res.Module != nil, diags)
		}
	})
}

func TestIntrospectionErrors(t *testing.T) {
	schema := func(types string) string {
		return `{"__schema":{"queryType":{"name":"Q"},"types":[` + types + `]}}`
	}
	obj := func(field string) string {
		return `{"kind":"OBJECT","name":"Q","fields":[` + field + `]}`
	}
	f := func(typ string) string { return `{"name":"a","type":` + typ + `}` }
	str := `{"kind":"SCALAR","name":"String"}`
	for _, tc := range []struct{ name, text, want, says string }{
		{"empty", "", "1:1 graphql::syntax", "the end of the file"},
		{"not json", "type A { x: Int }", "1:1 graphql::syntax", "a JSON value must come here"},
		{"cut", `{"data":`, "1:9 graphql::syntax", "the end of the file"},
		{"after", `{"__schema":{}} 1`, "1:17 graphql::syntax", "nothing can come after"},
		{"bad string", `{"a":"\q"}`, "1:6 graphql::syntax", "no JSON"},
		{"unclosed string", `{"a":"b`, "1:6 graphql::syntax", "never closed"},
		{"no colon", `{"a" 1}`, "1:6 graphql::syntax", "\":\" must come here"},
		{"not a schema", `{"data":{"hero":null}}`, "1:1 graphql::invalid", "no introspection result"},
		{"errors", `{"errors":[{"message":"no"}]}`, "1:1 graphql::invalid", "no introspection result"},
		{"array", `[]`, "1:1 graphql::invalid", "no introspection result"},
		{"null schema", `{"__schema":null}`, "1:1 graphql::invalid", "no introspection result"},
		{"no types", `{"__schema":{"queryType":{"name":"Q"}}}`, "1:34 graphql::undefined", "there is no type Q"},
		{"no kind", schema(`{"name":"Q"}`), "1:48 graphql::invalid", "no kind"},
		{"bad kind", schema(`{"kind":"TABLE","name":"Q"}`), "1:56 graphql::invalid", "TABLE is no kind of a type"},
		{"no name", schema(`{"kind":"OBJECT"}`), "1:48 graphql::invalid", "a type has no name"},
		{"number name", schema(`{"kind":"OBJECT","name":1}`), "1:72 graphql::invalid", "must be a string"},
		{"bad name", schema(`{"kind":"OBJECT","name":"a b"}`), "1:72 graphql::invalid", "no name in GraphQL"},
		{"fields not array", schema(`{"kind":"OBJECT","name":"Q","fields":{}}`), "1:85 graphql::invalid", "must be an array"},
		{"field not object", schema(`{"kind":"OBJECT","name":"Q","fields":[1]}`), "1:86 graphql::invalid", "must be an object"},
		{"no type", schema(obj(`{"name":"a"}`)), "1:86 graphql::invalid", "has no type"},
		{"no ofType", schema(obj(f(`{"kind":"LIST","ofType":null}`))), "1:105 graphql::invalid", "has no type"},
		{"non-null twice", schema(obj(f(`{"kind":"NON_NULL","ofType":{"kind":"NON_NULL","ofType":` + str + `}}`))), "1:105 graphql::invalid", "non-null twice"},
		{"bad default", schema(obj(`{"name":"a","type":` + str + `,"args":[{"name":"b","type":` + str + `,"defaultValue":"[1"}]}`)), "1:215 graphql::invalid", "is no value"},
		{"default not string", schema(obj(`{"name":"a","type":` + str + `,"args":[{"name":"b","type":` + str + `,"defaultValue":1}]}`)), "1:215 graphql::invalid", "a string that holds a value"},
		{"variable default", schema(obj(`{"name":"a","type":` + str + `,"args":[{"name":"b","type":` + str + `,"defaultValue":"$v"}]}`)), "1:215 graphql::invalid", "is no value"},
		{"description", schema(`{"kind":"OBJECT","name":"Q","description":1}`), "1:90 graphql::invalid", "must be a string"},
		{"location", `{"__schema":{"queryType":{"name":"Q"},"types":[` + obj(f(str)) + `],"directives":[{"name":"d","locations":["HERE"]}]}}`, "1:182 graphql::invalid", "no place for a directive"},
		{"too deep", strings.Repeat("[", 300), "1:257 graphql::syntax", "nested more than 256"},
		{"no query root", `{"__schema":{"queryType":null,"mutationType":{"name":"Q"},"types":[` + obj(f(str)) + `]}}`, "1:13 graphql::invalid", "names no root of query"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, diags, err := compileText(t, "schema.json", tc.text)
			if err != ErrFailed || res.Module != nil {
				t.Fatalf("err = %v, module %v, diagnostics %v", err, res.Module != nil, diags)
			}
			for _, d := range diags {
				if d.Severity != diag.Error {
					continue
				}
				got := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(d.Span.String(), "schema.json"), ":") + " " + d.Code)
				if got != tc.want || !strings.Contains(d.Message, tc.says) {
					t.Errorf("got %s %q, want %s %q", got, d.Message, tc.want, tc.says)
				}
				return
			}
			t.Errorf("no error in %v", diags)
		})
	}
}
