package driver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// shop is an OpenAPI document that the cases below change.
const shop = `openapi: 3.1.0
info: {title: Shop, version: 1.0.0}
paths:
  /items/{id}:
    get:
      operationId: getItem
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
        - {name: q, in: query, schema: {type: string}}
      responses:
        '200':
          description: ok
          content: {application/json: {schema: {$ref: '#/components/schemas/Item'}}}
components:
  schemas:
    Item:
      type: object
      required: [name]
      properties:
        name: {type: string}
        size: {type: integer, format: int32}
        color: {type: string, enum: [red, blue]}
`

// againstDoc writes old and now as api.yaml in two directories, loads the new
// one, and returns what it breaks compared with the old file, as codes.
func againstDoc(t *testing.T, old, now string) []string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"old": old, "new": now} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "api.yaml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{Inputs: []string{filepath.Join(dir, "new", "api.yaml")}}
	var c diag.Collector
	res, err := Load(context.Background(), opts, &c)
	if err != nil {
		t.Fatalf("%v: %v", err, c.All())
	}
	var codes []string
	for _, rev := range []string{filepath.Join(dir, "old", "api.yaml"), filepath.Join(dir, "old")} {
		var found diag.Collector
		if err := Against(context.Background(), opts, res, rev, &found); err != nil {
			t.Fatalf("%v: %v", err, found.All())
		}
		var these []string
		for _, d := range found.All() {
			these = append(these, d.Severity.String()+" "+strings.TrimPrefix(d.Code, "kiln::breaking::"))
		}
		if codes != nil && strings.Join(codes, ",") != strings.Join(these, ",") {
			t.Errorf("the file gives %v and the directory %v", codes, these)
		}
		codes = these
	}
	return codes
}

func TestAgainstOpenAPI(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit []string // old, new, ...
		want string
	}{
		{"nothing", nil, ""},
		{"a property added and the order changed", []string{"        name: {type: string}\n        size: {type: integer, format: int32}\n",
			"        size: {type: integer, format: int32}\n        weight: {type: number}\n        name: {type: string}\n"}, ""},
		{"another title", []string{"title: Shop", "title: Store"}, ""},
		{"a property removed", []string{"        size: {type: integer, format: int32}\n", ""}, "error removed"},
		{"another type", []string{"format: int32", "format: int64"}, "error field-type"},
		{"now required", []string{"name: q, in: query,", "name: q, in: query, required: true,"}, "error field-behavior"},
		{"required in a response", []string{"required: [name]", "required: [name, size]"}, ""},
		{"a value removed", []string{"[red, blue]", "[red]"}, "error removed"},
		{"a value spelled otherwise", []string{"[red, blue]", "[Red, blue]"}, "error value-json-name"},
		{"another path", []string{"/items/{id}", "/things/{id}"}, "error method-http"},
		{"in a beta", []string{"        size: {type: integer, format: int32}\n", ""}, "warning removed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := shop
			if strings.Contains(tc.name, "beta") {
				old = strings.Replace(shop, "version: 1.0.0", "version: 1.0.0-beta", 1)
			}
			got := againstDoc(t, old, strings.NewReplacer(tc.edit...).Replace(old))
			if strings.Join(got, ", ") != tc.want {
				t.Errorf("got %v, want %q", got, tc.want)
			}
		})
	}
}

func TestLoadOpenAPI(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "api.yaml")
	if err := os.WriteFile(doc, []byte(shop), 0o644); err != nil {
		t.Fatal(err)
	}
	var c diag.Collector
	res, err := Load(context.Background(), Options{Inputs: []string{doc}}, &c)
	if err != nil || res.Module == nil || res.Descriptors != nil || len(res.Roots) != 1 {
		t.Fatalf("err %v, result %+v, %v", err, res, c.All())
	}
	if HasDescriptors([]string{doc}) || !HasDescriptors([]string{dir, "a.proto"}) {
		t.Error("HasDescriptors is wrong")
	}
	c = diag.Collector{}
	_, err = Load(context.Background(), Options{Inputs: []string{doc, filepath.Join(dir, "a.proto")}}, &c)
	if all := c.All(); !errors.Is(err, ErrFailed) || len(all) != 1 || all[0].Code != CodeMixed {
		t.Errorf("mixed inputs: %v, %v", err, all)
	}
}
