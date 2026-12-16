package naming

import "testing"

func TestKeywords(t *testing.T) {
	cases := []struct {
		name string
		is   func(string) bool
		yes  []string
		no   []string
	}{
		{"GoKeyword", GoKeyword, []string{"type", "range", "map", "func", "go"}, []string{"typ", "author", "id", "", "int"}},
		{"RustKeyword", RustKeyword, []string{"fn", "impl", "self", "Self", "gen", "try"}, []string{"func", "id", "", "string"}},
		{"TSKeyword", TSKeyword, []string{"typeof", "delete", "interface", "undefined", "await"}, []string{"type", "id", "", "string"}},
	}
	for _, c := range cases {
		for _, w := range c.yes {
			if !c.is(w) {
				t.Errorf("%s(%q) = false, want true", c.name, w)
			}
		}
		for _, w := range c.no {
			if c.is(w) {
				t.Errorf("%s(%q) = true, want false", c.name, w)
			}
		}
	}
}

func TestRustIdent(t *testing.T) {
	check(t, "RustIdent", RustIdent, map[string]string{
		"name": "name", "type": "r#type", "match": "r#match", "gen": "r#gen",
		"self": "self_", "Self": "Self_", "crate": "crate_", "super": "super_",
	})
}
