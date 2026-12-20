// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package lexicon reads kiln's English lexicon and naming rules: parts of
// speech, lemmas, plurals, verb forms, synonyms, derivations, antonyms,
// closed word classes and abbreviations, and the rules API names follow.
//
// It holds no word lists and no rules of its own. Everything comes from
// data/lexicon.binpb, a kiln.lexicon.v1.Bundle (abi/proto/kiln/lexicon/v1)
// built by abi/go/lexicongen from Open English WordNet and the curated lists
// in abi/lexicon; see data/LICENSE. Readers in other languages load the same
// file and pass the same cases (abi/testdata/lexicon.json).
//
// Every answer is a pure function of that file: no network, no model, no
// randomness. The file is decoded once, on first use.
package lexicon

import (
	_ "embed"
	"strings"
	"sync"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
	"google.golang.org/protobuf/proto"
)

// Regenerate with "go run ./lexicongen" from abi/go.
//
//go:embed data/lexicon.binpb
var embedded []byte

// PartOfSpeech is a set of word classes.
type PartOfSpeech uint8

// The word classes: WordNet's four open classes, then the closed ones.
const (
	Noun PartOfSpeech = 1 << iota
	Verb
	Adjective
	Adverb
	Preposition
	Determiner
	Conjunction
)

var classOf = map[pb.WordClass]PartOfSpeech{
	pb.WordClass_WORD_CLASS_NOUN: Noun, pb.WordClass_WORD_CLASS_VERB: Verb,
	pb.WordClass_WORD_CLASS_ADJECTIVE: Adjective, pb.WordClass_WORD_CLASS_ADVERB: Adverb,
	pb.WordClass_WORD_CLASS_PREPOSITION: Preposition, pb.WordClass_WORD_CLASS_DETERMINER: Determiner,
	pb.WordClass_WORD_CLASS_CONJUNCTION: Conjunction,
}

// Has reports whether p contains every class in q.
func (p PartOfSpeech) Has(q PartOfSpeech) bool { return q != 0 && p&q == q }

// String names the classes in p: "noun|verb".
func (p PartOfSpeech) String() string {
	names := []string{"noun", "verb", "adjective", "adverb", "preposition", "determiner", "conjunction"}
	var out []string
	for i, n := range names {
		if p&(1<<i) != 0 {
			out = append(out, n)
		}
	}
	return strings.Join(out, "|")
}

type formRef struct {
	lemma *pb.Lemma
	kind  pb.FormKind
}

type relKey struct {
	kind pb.RelationKind
	word string
}

type classKey struct {
	class  PartOfSpeech
	source string
}

// index is a lexicon with its lookups.
type index struct {
	lx       *pb.Lexicon
	naming   *pb.NamingRules
	lemmas   map[string]*pb.Lemma
	forms    map[string][]formRef
	rels     map[relKey][]string
	closed   map[classKey]map[string]bool
	abbrs    map[string]*pb.Abbreviation
	prefer   map[string]string // expansion -> preferred short form
	whole    map[string]bool
	rules    map[pb.FormKind][]*pb.InflectionRule
	synClass []PartOfSpeech
}

var (
	once sync.Once
	en   *index
)

func get() *index {
	once.Do(func() {
		var b pb.Bundle
		if err := unmarshal(embedded, &b); err != nil {
			panic("lexicon: embedded data: " + err.Error())
		}
		en = newIndex(b.Lexicons[0], b.NamingRules[0])
	})
	return en
}

func unmarshal(data []byte, b *pb.Bundle) error { return proto.Unmarshal(data, b) }

func newIndex(lx *pb.Lexicon, nr *pb.NamingRules) *index {
	x := &index{lx: lx, naming: nr, lemmas: make(map[string]*pb.Lemma, len(lx.Lemmas)),
		forms: map[string][]formRef{}, rels: map[relKey][]string{}, closed: map[classKey]map[string]bool{},
		abbrs: map[string]*pb.Abbreviation{}, prefer: map[string]string{}, whole: map[string]bool{},
		rules: map[pb.FormKind][]*pb.InflectionRule{}}
	for _, l := range lx.Lemmas {
		x.lemmas[l.Word] = l
		for _, f := range l.Forms {
			x.forms[f.Text] = append(x.forms[f.Text], formRef{l, f.Kind})
		}
	}
	for _, r := range lx.Relations {
		k := relKey{r.Kind, r.Word}
		x.rels[k] = append(x.rels[k], r.Target)
	}
	for _, c := range lx.ClosedClasses {
		for _, k := range []classKey{{classOf[c.WordClass], ""}, {classOf[c.WordClass], c.Source}} {
			if x.closed[k] == nil {
				x.closed[k] = map[string]bool{}
			}
			for _, w := range c.Words {
				x.closed[k][w] = true
			}
		}
	}
	for _, a := range lx.Abbreviations {
		x.abbrs[a.ShortForm] = a
		if a.Preferred {
			x.prefer[a.Expansion] = a.ShortForm
		}
	}
	for _, w := range lx.WholeTerms {
		x.whole[w] = true
	}
	for _, r := range lx.InflectionRules {
		x.rules[r.Kind] = append(x.rules[r.Kind], r)
	}
	x.synClass = make([]PartOfSpeech, len(lx.SynonymGroups))
	for i, g := range lx.SynonymGroups {
		x.synClass[i] = classOf[g.WordClass]
	}
	return x
}

// Source returns the sources of the data: id, title and URL of each.
func Source() [][3]string {
	var out [][3]string
	for _, s := range get().lx.Sources {
		out = append(out, [3]string{s.Id, s.Title, s.Url})
	}
	return out
}
