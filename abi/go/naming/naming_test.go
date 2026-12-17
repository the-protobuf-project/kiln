// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package naming

import (
	"encoding/json"
	"os"
	"testing"
)

// shared is abi/testdata/naming.json. The tests of abi/rust and abi/c read
// the same file, so the three give the same names.
type shared struct {
	GoName      [][2]string                            `json:"go_name"`
	Camel       [][2]string                            `json:"camel"`
	LowerFirst  [][2]string                            `json:"lower_first"`
	Snake       [][2]string                            `json:"snake"`
	UpperSnake  [][2]string                            `json:"upper_snake"`
	GoPackage   [][2]string                            `json:"go_package"`
	Ident       [][2]string                            `json:"ident"`
	Plural      [][2]string                            `json:"plural"`
	SnakePlural [][2]string                            `json:"snake_plural"`
	GoDoc       [][2]string                            `json:"go_doc"`
	RustIdent   [][2]string                            `json:"rust_ident"`
	GoKeyword   []keywordCase                          `json:"go_keyword"`
	RustKeyword []keywordCase                          `json:"rust_keyword"`
	TSKeyword   []keywordCase                          `json:"ts_keyword"`
	GoFile      [][]struct{ Name, Guard, Want string } `json:"go_file"`
	Unique      [][]struct{ Base, Want string }        `json:"unique"`
}

// keywordCase is a word and whether it is reserved: ["type", true].
type keywordCase struct {
	Word     string
	Reserved bool
}

func (k *keywordCase) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &[]any{&k.Word, &k.Reserved})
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
		pairs [][2]string
	}{
		"GoName": {GoName, s.GoName}, "Camel": {Camel, s.Camel}, "LowerFirst": {LowerFirst, s.LowerFirst},
		"Snake": {Snake, s.Snake}, "UpperSnake": {UpperSnake, s.UpperSnake}, "GoPackage": {GoPackage, s.GoPackage},
		"Ident": {Ident, s.Ident}, "Plural": {Plural, s.Plural}, "SnakePlural": {SnakePlural, s.SnakePlural},
		"GoDoc": {GoDoc, s.GoDoc}, "RustIdent": {RustIdent, s.RustIdent},
	} {
		if len(c.pairs) == 0 {
			t.Errorf("no cases for %s", name)
		}
		for _, p := range c.pairs {
			if got := c.f(p[0]); got != p[1] {
				t.Errorf("%s(%q) = %q, want %q", name, p[0], got, p[1])
			}
		}
	}
}

func TestKeywords(t *testing.T) {
	s := load(t)
	for name, c := range map[string]struct {
		is    func(string) bool
		cases []keywordCase
	}{"GoKeyword": {GoKeyword, s.GoKeyword}, "RustKeyword": {RustKeyword, s.RustKeyword}, "TSKeyword": {TSKeyword, s.TSKeyword}} {
		if len(c.cases) == 0 {
			t.Errorf("no cases for %s", name)
		}
		for _, k := range c.cases {
			if got := c.is(k.Word); got != k.Reserved {
				t.Errorf("%s(%q) = %v, want %v", name, k.Word, got, k.Reserved)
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
	for _, run := range s.Unique {
		used := map[string]bool{}
		for _, c := range run {
			if got := Unique(c.Base, used); got != c.Want {
				t.Errorf("Unique(%q) = %q, want %q", c.Base, got, c.Want)
			}
		}
	}
}
