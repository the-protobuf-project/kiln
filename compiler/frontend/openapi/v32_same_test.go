package openapi_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir/export"
)

// TestV32Same checks that a 3.2 document has the graph of the same API written
// as 3.1: the parameter in the querystring is the query parameters that its
// object schema has, and the other additions of 3.2 are no part of the graph.
// The ir-json is the same too, but for the edition, the spans and the place of
// those parameters.
func TestV32Same(t *testing.T) {
	graph := func(dir string) (string, string) {
		res, diags, err := compile(t, dir)
		if err != nil {
			t.Fatalf("%s: %v %v", dir, err, diags)
		}
		out, _, _ := strings.Cut(describe(res, diags), "---\n")
		data, err := export.JSON(res.Module, nil)
		if err != nil {
			t.Fatal(err)
		}
		return out, string(data)
	}
	new, newJSON := graph("testdata/v32")
	old, oldJSON := graph("testdata/v31")
	if !strings.Contains(new, "edition 3.2\n") || !strings.Contains(old, "edition 3.1\n") {
		t.Fatalf("editions: %s %s", new, old)
	}
	if new = strings.Replace(new, "edition 3.2", "edition 3.1", 1); new != old {
		t.Errorf("the graphs differ:\n%s\nwant:\n%s", new, old)
	}
	if got := strings.Count(newJSON, `"location": "querystring"`); got != 3 {
		t.Errorf("%d fields in the querystring, want 3", got)
	}
	a, b := plain(t, newJSON), plain(t, oldJSON)
	query(a)
	if !reflect.DeepEqual(a, b) {
		x, _ := json.MarshalIndent(a, "", " ")
		y, _ := json.MarshalIndent(b, "", " ")
		t.Errorf("the ir-json differs:\n%s\nwant:\n%s", x, y)
	}
}

// query makes the fields in the querystring of the tree v fields in the query.
func query(v any) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if s, _ := x.(string); k == "location" && s == "querystring" {
				v[k] = "query"
			}
			query(x)
		}
	case []any:
		for _, x := range v {
			query(x)
		}
	}
}
