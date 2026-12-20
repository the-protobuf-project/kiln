package openapi

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// compileText compiles text as the only document, called name. Nothing is
// read from disk unless the text refers to another file.
func compileText(t testing.TB, name, text string) (*Result, []diag.Diagnostic, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "in")
	var c diag.Collector
	opts := Options{Inputs: []string{filepath.Join(dir, name)}, Replace: map[string][]byte{name: []byte(text)}}
	res, err := Compile(context.Background(), opts, &c)
	if res == nil || res.Sources == nil {
		t.Fatal("Compile returned no result")
	}
	return res, c.All(), err
}

func TestErrors(t *testing.T) {
	const head = "openapi: 3.1.0\ninfo: {title: T, version: '1'}\n"
	for _, tc := range []struct {
		name, file, text string
		want             string // "line:col code" of the first error
		says             string
	}{
		{"swagger", "api.yaml", "swagger: '1.2'\ninfo: {title: T}\n", "1:1 openapi::version", "Swagger 2.0"},
		{"no version", "api.yaml", "info: {title: T}\n", "1:1 openapi::version", "not an OpenAPI document"},
		{"version 4", "api.json", `{"openapi": "4.0.0"}`, "1:2 openapi::version", "not version \"4.0.0\""},
		{"no info", "api.yaml", "openapi: 3.0.0\n", "1:1 openapi::invalid", "no info"},
		{"no title", "api.yaml", "openapi: 3.0.0\ninfo: {version: '1'}\n", "2:7 openapi::invalid", "no title"},
		{"empty", "api.yaml", "", "api.yaml openapi::syntax", "empty"},
		{"bad yaml", "api.yaml", "openapi: [\n", "1:1 openapi::syntax", "not valid YAML"},
		{"two documents", "api.yaml", head + "---\nb: 1\n", "3:1 openapi::syntax", "second YAML document"},
		{"bad json", "api.json", `{"openapi": "3.1.0",}`, "1:21 openapi::syntax", "not valid JSON"},
		{"duplicate key", "api.yaml", head + "paths: {}\npaths: {}\n", "4:1 openapi::duplicate-key", "twice"},
		{"duplicate json key", "api.json", `{"openapi": "3.1.0", "openapi": "3.0.0"}`, "1:22 openapi::duplicate-key", "twice"},
		{"remote", "api.yaml", head + "components: {schemas: {A: {$ref: 'https://x.org/a.yaml'}}}\n", "3:34 openapi::remote-ref", "does not fetch"},
		{"protocol relative", "api.yaml", head + "components: {schemas: {A: {$ref: '//x.org/a.yaml'}}}\n", "3:34 openapi::remote-ref", "does not fetch"},
		{"unresolved", "api.yaml", head + "components: {schemas: {A: {$ref: '#/components/schemas/B'}}}\n", "3:34 openapi::unresolved-ref", "nothing at /components/schemas/B"},
		{"missing file", "api.yaml", head + "components: {schemas: {A: {$ref: 'b.yaml#/B'}}}\n", "3:34 openapi::input", "cannot read b.yaml"},
		{"anchor", "api.yaml", head + "components: {schemas: {A: {$ref: '#B'}}}\n", "3:34 openapi::unresolved-ref", "anchor"},
		{"itself", "api.yaml", head + "components: {schemas: {A: {$ref: '#/components/schemas/A'}}}\n", "3:34 openapi::cycle", "itself"},
		{"in a circle", "api.yaml", head + "components: {schemas: {A: {$ref: '#/components/schemas/B'}, B: {$ref: '#/components/schemas/A'}}}\n", "3:34 openapi::cycle", "itself"},
		{"no type", "api.yaml", head + "components: {schemas: {A: {type: thing}}}\n", "3:34 openapi::invalid", "\"thing\" is no type"},
		{"no slash", "api.yaml", head + "paths: {pets: {get: {responses: {}}}}\n", "3:9 openapi::invalid", "must start with /"},
		{"bad parameter", "api.yaml", head + "paths: {/a: {get: {parameters: [{name: x, in: body}], responses: {}}}}\n", "3:33 openapi::invalid", "a parameter needs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, diags, err := compileText(t, tc.file, tc.text)
			if err != ErrFailed || res.Module != nil {
				t.Fatalf("err = %v, module %v, diagnostics %v", err, res.Module != nil, diags)
			}
			for _, d := range diags {
				if d.Severity != diag.Error {
					continue
				}
				got := strings.TrimPrefix(d.Span.String(), tc.file+":") + " " + d.Code
				if got != tc.want || !strings.Contains(d.Message, tc.says) {
					t.Errorf("got %s %q, want %s %q", got, d.Message, tc.want, tc.says)
				}
				return
			}
			t.Errorf("no error in %v", diags)
		})
	}
}
