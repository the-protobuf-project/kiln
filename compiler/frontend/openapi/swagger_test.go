package openapi

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// mini is the document of the issue that asked for Swagger 2.0.
const mini = `{
 "swagger": "2.0",
 "info": {"title": "Mini", "version": "1.0.0"},
 "paths": {"/pets": {"get": {"operationId": "listPets", "responses": {"200": {
  "description": "ok", "schema": {"type": "array", "items": {"$ref": "#/definitions/Pet"}}}}}}},
 "definitions": {"Pet": {"type": "object", "properties": {"name": {"type": "string"}}}}
}`

func TestSwaggerMini(t *testing.T) {
	res, diags, err := compileText(t, "swagger.json", mini)
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	ref, _ := res.Module.FileByPath("swagger.json")
	f := res.Module.Files[ref.Index]
	if f.Edition != "2.0" || f.Package != "mini.v1" {
		t.Errorf("edition %q, package %q", f.Edition, f.Package)
	}
	for _, want := range []string{"mini.v1.Pet", "mini.v1.ListPetsResponse", "mini.v1.DefaultService"} {
		found := false
		for _, m := range res.Module.Messages {
			found = found || m.Name == want
		}
		for _, s := range res.Module.Services {
			found = found || s.Name == want
		}
		if !found {
			t.Errorf("no %s in the graph", want)
		}
	}
}

// compileFiles compiles the first of files, with the others next to it.
func compileFiles(t testing.TB, files map[string]string, first string) ([]diag.Diagnostic, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "in")
	opts := Options{Inputs: []string{filepath.Join(dir, first)}, Replace: map[string][]byte{}}
	for name, data := range files {
		opts.Replace[name] = []byte(data)
	}
	var c diag.Collector
	_, err := Compile(context.Background(), opts, &c)
	return c.All(), err
}

func TestSwaggerParts(t *testing.T) {
	diags, err := compileFiles(t, map[string]string{
		"api.json": `{"swagger": "2.0", "info": {"title": "T", "version": "1"},
 "paths": {"/a": {"get": {"responses": {"200": {"description": "ok", "schema": {"$ref": "defs.json#/definitions/Owner"}}}}}}}`,
		"defs.json": `{"definitions": {"Owner": {"type": "object", "properties": {"home": {"$ref": "#/definitions/Home"}}},
 "Home": {"type": "string", "x-note": 1}}}`,
	}, "api.json")
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
}

func TestSwaggerErrors(t *testing.T) {
	const head = `{"swagger": "2.0", "info": {"title": "T", "version": "1"}`
	for _, tc := range []struct {
		name, text, want, says string
	}{
		{"version", `{"swagger": "1.2"}`, "1:2 openapi::version", "not version \"1.2\""},
		{"missing definition", head + `, "definitions": {"A": {"$ref": "#/definitions/B"}}}`, "1:90 openapi::unresolved-ref", "nothing at /definitions/B"},
		{"missing response", head + `, "paths": {"/a": {"get": {"responses": {"200": {"$ref": "#/responses/R"}}}}}}`, "1:115 openapi::unresolved-ref", "nothing at /responses/R"},
		{"no type", head + `, "paths": {"/a": {"get": {"parameters": [{"name": "x", "in": "query"}], "responses": {}}}}}`, "1:100 openapi::invalid", "needs a type"},
		{"bad type", head + `, "definitions": {"A": {"type": "thing"}}}`, "1:90 openapi::invalid", "\"thing\" is no type"},
		{"no flow", head + `, "securityDefinitions": {"k": {"type": "oauth2"}}}`, "1:89 openapi::invalid", "needs a flow"},
		{"bad flow", head + `, "securityDefinitions": {"k": {"type": "oauth2", "flow": "x"}}}`, "1:116 openapi::invalid", "flow must be"},
		{"host", head + `, "host": 1}`, "1:68 openapi::invalid", "host must be text"},
		{"no name", head + `, "paths": {"/a": {"post": {"parameters": [{"in": "formData", "type": "string"}], "responses": {}}}}}`, "1:101 openapi::invalid", "needs a name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, diags, err := compileText(t, "api.json", tc.text)
			if err != ErrFailed || res.Module != nil {
				t.Fatalf("err = %v, diagnostics %v", err, diags)
			}
			for _, d := range diags {
				if d.Severity != diag.Error {
					continue
				}
				got := strings.TrimPrefix(d.Span.String(), "api.json:") + " " + d.Code
				if got != tc.want || !strings.Contains(d.Message, tc.says) {
					t.Errorf("got %s %q, want %s %q", got, d.Message, tc.want, tc.says)
				}
				return
			}
			t.Errorf("no error in %v", diags)
		})
	}
}

// TestSwaggerNames checks that nothing said about a 2.0 document names a key
// that only 3.0 has.
func TestSwaggerNames(t *testing.T) {
	_, diags, err := compileText(t, "api.json", `{"swagger": "2.0", "info": {"title": "T", "version": "1"},
 "securityDefinitions": {"k": {"type": "apiKey", "name": "x", "in": "header"}},
 "paths": {"/a": {"post": {"parameters": [
   {"name": "ids", "in": "query", "type": "array", "items": {"type": "string"}, "collectionFormat": "csv"},
   {"name": "b", "in": "body", "schema": {"type": "string"}, "x-extra": true}], "responses": {}}}}}`)
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	seen := false
	for _, d := range diags {
		for _, bad := range []string{"securitySchemes", "securityDefinitions", "style", "explode", "components"} {
			if strings.Contains(d.Message, bad) {
				t.Errorf("%s: %q names %s", d.Span, d.Message, bad)
			}
		}
		seen = seen || strings.Contains(d.Message, "collectionFormat")
	}
	if !seen {
		t.Errorf("collectionFormat is not reported: %v", diags)
	}
}
