package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// store is a GraphQL schema that the cases below change.
const store = `type Query {
  item(id: ID!, q: String): Item
  items(first: Int = 10): [Item!]!
}

type Mutation {
  addItem(name: String!): Item
}

type Item {
  name: String!
  size: Int
  color: Color
}

enum Color { RED BLUE }
`

// againstSchema writes old and now as schema.graphql in two directories,
// loads the new one, and returns what it breaks compared with the old file,
// and with the directory, as codes.
func againstSchema(t *testing.T, old, now string) []string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"old": old, "new": now} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "schema.graphql"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{Inputs: []string{filepath.Join(dir, "new", "schema.graphql")}}
	var c diag.Collector
	res, err := Load(context.Background(), opts, &c)
	if err != nil {
		t.Fatalf("%v: %v", err, c.All())
	}
	var codes []string
	for _, rev := range []string{filepath.Join(dir, "old", "schema.graphql"), filepath.Join(dir, "old")} {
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

func TestAgainstGraphQL(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit []string // old, new, ...
		want string
	}{
		{"nothing", nil, ""},
		{"a field added and the order changed", []string{"  name: String!\n  size: Int\n", "  size: Int\n  weight: Float\n  name: String!\n"}, ""},
		{"a field removed", []string{"  size: Int\n", ""}, "error removed"},
		{"another type", []string{"size: Int", "size: Float"}, "error field-type"},
		{"an argument now required", []string{"q: String)", "q: String!)"}, "error field-behavior"},
		{"a default given", []string{"first: Int = 10", "first: Int = 20"}, "error field-default"},
		{"a value removed", []string{"{ RED BLUE }", "{ RED }"}, "error removed"},
		{"a query removed", []string{"  item(id: ID!, q: String): Item\n", ""}, "error removed, error removed"},
		{"a list now", []string{"color: Color", "color: [Color!]"}, "error field-type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := againstSchema(t, store, strings.NewReplacer(tc.edit...).Replace(store))
			if strings.Join(got, ", ") != tc.want {
				t.Errorf("got %v, want %q", got, tc.want)
			}
		})
	}
}

func TestLoadGraphQL(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"a.graphql": "type Query { a: A }", "b.gql": "type A { b: Int }"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inputs := []string{filepath.Join(dir, "a.graphql"), filepath.Join(dir, "b.gql")}
	var c diag.Collector
	res, err := Load(context.Background(), Options{Inputs: inputs}, &c)
	if err != nil || res.Module == nil || res.Descriptors != nil || len(res.Roots) != 2 || HasDescriptors(inputs) {
		t.Fatalf("err %v, result %+v, %v", err, res, c.All())
	}
	c = diag.Collector{}
	_, err = Load(context.Background(), Options{Inputs: []string{inputs[0], filepath.Join(dir, "api.yaml")}}, &c)
	if all := c.All(); err != ErrFailed || len(all) != 1 || all[0].Code != CodeMixed {
		t.Errorf("mixed inputs: %v, %v", err, all)
	}
}
