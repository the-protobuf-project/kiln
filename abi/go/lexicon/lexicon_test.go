// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package lexicon

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
)

// shared is abi/testdata/lexicon.json, the cases every reader passes.
type shared struct {
	Lemma          [][3]string  `json:"lemma"`
	Singular       [][2]string  `json:"singular"`
	Plural         [][2]string  `json:"plural"`
	PastParticiple [][2]string  `json:"past_participle"`
	Past           [][2]string  `json:"past"`
	Gerund         [][2]string  `json:"gerund"`
	Present        [][2]string  `json:"present"`
	Agent          [][2]string  `json:"agent"`
	VerbOf         [][2]string  `json:"verb_of"`
	NounOf         [][2]string  `json:"noun_of"`
	Antonym        [][2]string  `json:"antonym"`
	Abbreviate     [][2]string  `json:"abbreviate"`
	POS            [][2]string  `json:"pos"`
	Split          []splitCase  `json:"split"`
	Naming         []namingCase `json:"naming"`
}

type splitCase struct {
	In   string
	Want []string
}

func (c *splitCase) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &[]any{&c.In, &c.Want})
}

type namingCase struct {
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Repeated    bool     `json:"repeated"`
	Parent      string   `json:"parent"`
	Zero        bool     `json:"zero"`
	MethodClass string   `json:"method_class"`
	Want        string   `json:"want"`
	Rules       []string `json:"rules"`
}

func load(t *testing.T, name string, v any) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

var classNames = map[string]PartOfSpeech{"noun": Noun, "verb": Verb, "adjective": Adjective, "adverb": Adverb}

func TestShared(t *testing.T) {
	var s shared
	load(t, "lexicon.json", &s)
	for _, c := range s.Lemma {
		if got := Lemma(c[0], classNames[c[1]]); got != c[2] {
			t.Errorf("Lemma(%q, %s) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	pairs := []struct {
		name  string
		cases [][2]string
		fn    func(string) string
	}{
		{"Singular", s.Singular, Singular}, {"Plural", s.Plural, Plural},
		{"PastParticiple", s.PastParticiple, PastParticiple}, {"Past", s.Past, Past},
		{"Gerund", s.Gerund, Gerund}, {"Present", s.Present, Present}, {"Agent", s.Agent, Agent},
		{"VerbOf", s.VerbOf, VerbOf}, {"NounOf", s.NounOf, NounOf}, {"Antonym", s.Antonym, Antonym},
		{"Abbreviate", s.Abbreviate, func(w string) string { a, _ := Abbreviate(w); return a }},
		{"POS", s.POS, func(w string) string { return POS(w).String() }},
	}
	for _, p := range pairs {
		if len(p.cases) == 0 {
			t.Errorf("no %s cases", p.name)
		}
		for _, c := range p.cases {
			if got := p.fn(c[0]); got != c[1] {
				t.Errorf("%s(%q) = %q, want %q", p.name, c[0], got, c[1])
			}
		}
	}
	for _, c := range s.Split {
		if got := SplitIdentifier(c.In); !slices.Equal(got, c.Want) {
			t.Errorf("SplitIdentifier(%q) = %q, want %q", c.In, got, c.Want)
		}
	}
	for _, c := range s.Naming {
		r := Request{Kind: pb.NameKind(pb.NameKind_value[c.Kind]), Name: c.Name, Type: pb.ValueType(pb.ValueType_value[c.Type]),
			Repeated: c.Repeated, Parent: c.Parent, Zero: c.Zero, MethodClass: c.MethodClass}
		got := Name(r)
		if got.Name != c.Want || !slices.Equal(got.Rules, c.Rules) {
			t.Errorf("Name(%+v) = %q %q, want %q %q", c, got.Name, got.Rules, c.Want, c.Rules)
		}
	}
}

// TestAPILinter checks the lexicon's side of abi/testdata/lexicon_apilinter.json,
// lexcmp's comparison with api-linter on real API names: the lexicon still
// gives what is recorded, so a disagreement cannot come or go unseen.
func TestAPILinter(t *testing.T) {
	type pair struct {
		In, Lexicon string
		APILinter   string `json:"api_linter"`
		Agree       bool
	}
	var r map[string]json.RawMessage
	load(t, "lexicon_apilinter.json", &r)
	fns := map[string]func(string) string{
		"plural":   Plural,
		"singular": Singular,
		"is_plural": func(w string) string {
			return boolString(IsPlural(w) || IsUncountable(w))
		},
		"prepositions": func(w string) string { return boolString(InClass(w, Preposition, "api-linter")) },
	}
	for key, fn := range fns {
		var ps []pair
		if err := json.Unmarshal(r[key], &ps); err != nil {
			t.Fatal(err)
		}
		for _, p := range ps {
			if got := fn(p.In); got != p.Lexicon {
				t.Errorf("%s(%q) = %q, recorded %q", key, p.In, got, p.Lexicon)
			}
			if p.Agree != (p.Lexicon == p.APILinter) {
				t.Errorf("%s(%q): agree is %v", key, p.In, p.Agree)
			}
		}
	}
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// TestPrepositionLists checks that the list kiln lint uses is in the
// lexicon's preposition class, so a name the rules form never has a word
// kiln lint flags.
func TestPrepositionLists(t *testing.T) {
	for _, w := range strings.Fields("after at before between but by except for from in including into of over since to toward under upon with within without") {
		if !InClass(w, Preposition, "api-linter") || !IsPreposition(w) {
			t.Errorf("%q is not in the api-linter list", w)
		}
	}
}

func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		var x pb.Bundle
		if err := unmarshal(embedded, &x); err != nil {
			b.Fatal(err)
		}
		newIndex(x.Lexicons[0], x.NamingRules[0])
	}
}

func BenchmarkSingular(b *testing.B) {
	get()
	for b.Loop() {
		Singular("statuses")
	}
}

func BenchmarkPastParticiple(b *testing.B) {
	get()
	for b.Loop() {
		PastParticiple("create")
	}
}

func BenchmarkName(b *testing.B) {
	get()
	r := Request{Kind: pb.NameKind_NAME_KIND_FIELD, Name: "completed_at", Type: pb.ValueType_VALUE_TYPE_TIMESTAMP}
	for b.Loop() {
		Name(r)
	}
}
