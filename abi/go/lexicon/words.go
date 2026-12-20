// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package lexicon

import (
	"strings"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
)

// Known reports whether word, as written, is a lemma of a class in pos.
func Known(word string, pos PartOfSpeech) bool {
	l := get().lemmas[strings.ToLower(word)]
	if l == nil {
		return false
	}
	for _, c := range l.WordClasses {
		if pos&classOf[c] != 0 {
			return true
		}
	}
	return false
}

// POS returns every class word can belong to, as written or inflected
// (created: verb and adjective).
func POS(word string) PartOfSpeech {
	x := get()
	w := strings.ToLower(word)
	var p PartOfSpeech
	if l := x.lemmas[w]; l != nil {
		for _, c := range l.WordClasses {
			p |= classOf[c]
		}
	}
	for _, c := range []PartOfSpeech{Noun, Verb, Adjective} {
		if _, ok, _ := x.lemma(w, c); ok {
			p |= c
		}
	}
	return p
}

// InClass reports whether word is in the closed class c, in the list of the
// given source when source is not "" (the "api-linter" list is the one kiln
// lint uses).
func InClass(word string, c PartOfSpeech, source string) bool {
	return get().closed[classKey{c, source}][strings.ToLower(word)]
}

// IsPreposition reports whether word is a preposition.
func IsPreposition(word string) bool { return InClass(word, Preposition, "") }

// IsDeterminer reports whether word is a determiner.
func IsDeterminer(word string) bool { return InClass(word, Determiner, "") }

// IsConjunction reports whether word is a conjunction.
func IsConjunction(word string) bool { return InClass(word, Conjunction, "") }

// Expand returns what an abbreviation stands for and the id of its source.
func Expand(abbr string) (expansion, source string, ok bool) {
	a := get().abbrs[strings.ToLower(abbr)]
	if a == nil {
		return "", "", false
	}
	return a.Expansion, a.Source, true
}

// Abbreviate returns the abbreviation names use for word (configuration:
// config), or word and false.
func Abbreviate(word string) (string, bool) {
	w := strings.ToLower(word)
	if s, ok := get().prefer[w]; ok {
		return s, true
	}
	return w, false
}

// IsAbbreviation reports whether word is a known abbreviation or acronym.
func IsAbbreviation(word string) bool { return get().abbrs[strings.ToLower(word)] != nil }

// Senses returns the synonym groups of word used as pos, one per sense, most
// frequent first; each includes word.
func Senses(word string, pos PartOfSpeech) [][]string {
	x := get()
	w, _, _ := x.lemma(strings.ToLower(word), pos)
	l := x.lemmas[w]
	if l == nil {
		return nil
	}
	var out [][]string
	for _, s := range l.Senses {
		if x.synClass[s] == pos {
			out = append(out, x.lx.SynonymGroups[s].Words)
		}
	}
	return out
}

// Synonyms returns the words of Senses, in order, without word itself. Rare
// senses bring far synonyms (remove: murder); use Senses to keep them apart.
func Synonyms(word string, pos PartOfSpeech) []string {
	seen := map[string]bool{}
	var out []string
	for _, g := range Senses(word, pos) {
		for _, w := range g {
			if !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	if len(out) > 0 {
		lw := Lemma(word, pos)
		for i, w := range out {
			if w == lw {
				return append(out[:i:i], out[i+1:]...)
			}
		}
	}
	return out
}

func (x *index) related(kind pb.RelationKind, w string) []string { return x.rels[relKey{kind, w}] }

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// VerbOf returns the verb a noun names the act of: creation -> create,
// payment -> pay, search -> search; "" when there is none.
func VerbOf(noun string) string {
	return first(get().related(pb.RelationKind_RELATION_KIND_VERB, Singular(noun)))
}

// NounOf returns the noun that names the act of a verb: create -> creation,
// cancel -> cancellation, update -> update; "" when there is none.
func NounOf(verb string) string {
	return first(get().related(pb.RelationKind_RELATION_KIND_ACTION_NOUN, Lemma(verb, Verb)))
}

// Agent returns the noun for one who does the verb: create -> creator;
// "" when the lexicon has none.
func Agent(verb string) string {
	return first(get().related(pb.RelationKind_RELATION_KIND_AGENT, Lemma(verb, Verb)))
}

// Antonyms returns the words of opposite meaning, the common one first:
// start: stop, finish; min: max; before: after.
func Antonyms(word string) []string {
	x := get()
	w := strings.ToLower(word)
	if a := x.related(pb.RelationKind_RELATION_KIND_ANTONYM, w); len(a) > 0 {
		return a
	}
	for _, c := range []PartOfSpeech{Verb, Adjective, Noun} {
		if b, ok, _ := x.lemma(w, c); ok && b != w {
			if a := x.related(pb.RelationKind_RELATION_KIND_ANTONYM, b); len(a) > 0 {
				return a
			}
		}
	}
	return nil
}

// Antonym returns the first of Antonyms, or "".
func Antonym(word string) string { return first(Antonyms(word)) }
