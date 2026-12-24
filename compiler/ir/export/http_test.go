package export

import (
	"reflect"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

func TestVariables(t *testing.T) {
	v := func(pairs ...string) []irv1.PathVariable {
		var out []irv1.PathVariable
		for i := 0; i < len(pairs); i += 2 {
			out = append(out, irv1.PathVariable{Field: pairs[i], Template: pairs[i+1]})
		}
		return out
	}
	for path, want := range map[string][]irv1.PathVariable{
		"/v1/{name=shelves/*/books/*}":           v("name", "shelves/*/books/*"),
		"/v1/books/{name}":                       v("name", "*"),
		"/v1/{parent=shelves/*}/books/{book_id}": v("parent", "shelves/*", "book_id", "*"),
		"/v1/{book.name=shelves/*/books/*}":      v("book.name", "shelves/*/books/*"),
		"/v1/{name=files/**}:download":           v("name", "files/**"),
		"/v1/books":                              nil,
		"/v1/{name=shelves/*":                    nil,
	} {
		if got := variables(path); !reflect.DeepEqual(got, want) {
			t.Errorf("variables(%q) = %v, want %v", path, got, want)
		}
	}
}
