package openapi_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir/export"
)

// TestSwaggerSame checks that a Swagger 2.0 document has the graph of the same
// API written by hand as OpenAPI 3.0, with the names of everything the same, so
// that a comparison across the move finds no change. The ir-json is the same
// too, but for the edition.
func TestSwaggerSame(t *testing.T) {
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
	old, oldJSON := graph("testdata/swagger")
	hand, handJSON := graph("testdata/swagger30")
	if !strings.Contains(old, "edition 2.0\n") || !strings.Contains(hand, "edition 3.0\n") {
		t.Fatalf("editions: %s %s", old, hand)
	}
	if old = strings.Replace(old, "edition 2.0", "edition 3.0", 1); old != hand {
		t.Errorf("the graphs differ:\n%s\nwant:\n%s", old, hand)
	}
	if !strings.Contains(oldJSON, `"edition": "2.0"`) || !strings.Contains(handJSON, `"edition": "3.0"`) {
		t.Fatalf("editions in the ir-json: %s", oldJSON[:200])
	}
	a, b := plain(t, oldJSON), plain(t, handJSON)
	if !reflect.DeepEqual(a, b) {
		x, _ := json.MarshalIndent(a, "", " ")
		y, _ := json.MarshalIndent(b, "", " ")
		t.Errorf("the ir-json differs:\n%s\nwant:\n%s", x, y)
	}
	for _, want := range []string{"security_schemes", "authorizationCode", "clientCredentials", "servers", "location", "x-audit", "x-entity", "uuid"} {
		if !strings.Contains(oldJSON, want) {
			t.Errorf("the ir-json has no %s", want)
		}
	}
}

// plain returns the ir-json data as a tree without the spans, which are those
// of the text, and with the edition of 2.0 the same as that of 3.0.
func plain(t *testing.T, data string) any {
	t.Helper()
	var tree any
	if err := json.Unmarshal([]byte(data), &tree); err != nil {
		t.Fatal(err)
	}
	var strip func(v any)
	strip = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				if strings.HasSuffix(k, "span") {
					delete(v, k)
				} else if k == "edition" {
					v[k] = "3.0"
				} else {
					strip(x)
				}
			}
		case []any:
			for _, x := range v {
				strip(x)
			}
		}
	}
	strip(tree)
	return tree
}
