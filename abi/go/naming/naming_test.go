// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package naming

import (
	"encoding/json"
	"os"
	"testing"
)

// shared is abi/testdata/naming.json. The tests of abi/rust read the same
// file, so the two give the same names.
type shared struct {
	GoName      map[string]string                      `json:"go_name"`
	Camel       map[string]string                      `json:"camel"`
	LowerFirst  map[string]string                      `json:"lower_first"`
	Snake       map[string]string                      `json:"snake"`
	UpperSnake  map[string]string                      `json:"upper_snake"`
	GoPackage   map[string]string                      `json:"go_package"`
	Ident       map[string]string                      `json:"ident"`
	SnakePlural map[string]string                      `json:"snake_plural"`
	Plural      map[string]string                      `json:"plural"`
	GoDoc       map[string]string                      `json:"go_doc"`
	RustIdent   map[string]string                      `json:"rust_ident"`
	GoFile      [][]struct{ Name, Guard, Want string } `json:"go_file"`
	Unique      []struct{ Used, Calls, Want []string } `json:"unique"`
	Keywords    map[string]struct{ Yes, No []string }  `json:"keywords"`
}

// load reads the shared cases.
func load(t *testing.T) shared {
	t.Helper()
	data, err := os.ReadFile("../../testdata/naming.json")
	if err != nil {
		t.Fatal(err)
	}
	var s shared
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestConversions(t *testing.T) {
	s := load(t)
	for name, c := range map[string]struct {
		f     func(string) string
		cases map[string]string
	}{
		"GoName": {GoName, s.GoName}, "Camel": {Camel, s.Camel}, "LowerFirst": {LowerFirst, s.LowerFirst},
		"Snake": {Snake, s.Snake}, "UpperSnake": {UpperSnake, s.UpperSnake}, "GoPackage": {GoPackage, s.GoPackage},
		"Ident": {Ident, s.Ident}, "SnakePlural": {SnakePlural, s.SnakePlural}, "Plural": {Plural, s.Plural},
		"GoDoc": {GoDoc, s.GoDoc}, "RustIdent": {RustIdent, s.RustIdent},
	} {
		if len(c.cases) == 0 {
			t.Errorf("no cases for %s", name)
		}
		for in, want := range c.cases {
			if got := c.f(in); got != want {
				t.Errorf("%s(%q) = %q, want %q", name, in, got, want)
			}
		}
	}
}

func TestGoFileAndUnique(t *testing.T) {
	s := load(t)
	for _, run := range s.GoFile {
		used := map[string]bool{}
		for _, c := range run {
			if got := GoFile(c.Name, c.Guard, used); got != c.Want {
				t.Errorf("GoFile(%q, %q) = %q, want %q", c.Name, c.Guard, got, c.Want)
			}
		}
	}
	for _, c := range s.Unique {
		used := map[string]bool{}
		for _, u := range c.Used {
			used[u] = true
		}
		for i, base := range c.Calls {
			if got := Unique(base, used); got != c.Want[i] {
				t.Errorf("Unique(%q) call %d = %q, want %q", base, i, got, c.Want[i])
			}
		}
	}
}

func TestKeywords(t *testing.T) {
	s := load(t)
	for lang, is := range map[string]func(string) bool{"go": GoKeyword, "rust": RustKeyword, "ts": TSKeyword} {
		for _, w := range s.Keywords[lang].Yes {
			if !is(w) {
				t.Errorf("%s keyword %q: false, want true", lang, w)
			}
		}
		for _, w := range s.Keywords[lang].No {
			if is(w) {
				t.Errorf("%s keyword %q: true, want false", lang, w)
			}
		}
	}
}
