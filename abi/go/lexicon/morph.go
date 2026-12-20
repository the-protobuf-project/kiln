// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package lexicon

import (
	"strings"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
)

// The kinds of form each open class inflects into.
var kindsOf = map[PartOfSpeech][]pb.FormKind{
	Noun:      {pb.FormKind_FORM_KIND_PLURAL},
	Verb:      {pb.FormKind_FORM_KIND_PAST, pb.FormKind_FORM_KIND_PAST_PARTICIPLE, pb.FormKind_FORM_KIND_PRESENT_PARTICIPLE, pb.FormKind_FORM_KIND_THIRD_PERSON},
	Adjective: {pb.FormKind_FORM_KIND_COMPARATIVE, pb.FormKind_FORM_KIND_SUPERLATIVE},
}

// senses counts the senses of w in class c.
func (x *index) senses(w string, c PartOfSpeech) int {
	l := x.lemmas[w]
	if l == nil {
		return 0
	}
	n := 0
	for _, s := range l.Senses {
		if x.synClass[s] == c {
			n++
		}
	}
	return n
}

// lemma returns the lemma of w in class c: of the candidates (lemmas that
// list w as a form, and the inflection rules read backwards) the one with
// the most senses, w itself only when it has strictly more and no lemma
// lists w as its form. ok is false when
// no candidate is a lemma of c; guess is then the first candidate of the
// rules.
func (x *index) lemma(w string, c PartOfSpeech) (best string, ok bool, guess string) {
	n := 0
	try := func(cand string) {
		if cand != w && x.senses(cand, c) > n {
			best, n = cand, x.senses(cand, c)
		}
	}
	listed := false // a lemma lists w as its form: people is the plural of person
	for _, kind := range kindsOf[c] {
		for _, f := range x.forms[w] {
			if f.kind == kind {
				try(f.lemma.Word)
				listed = listed || f.lemma.Word == best
			}
		}
		for _, r := range x.rules[kind] {
			if cand, ok := backward(r, w); ok {
				if guess == "" {
					guess = cand
				}
				try(cand)
			}
		}
	}
	if own := x.senses(w, c); own > n && own > 0 && !listed {
		return w, true, guess
	}
	if best != "" {
		return best, true, guess
	}
	return w, false, guess
}

// forward applies a rule to a lemma.
func forward(r *pb.InflectionRule, w string) (string, bool) {
	stem, ok := strings.CutSuffix(w, r.LemmaSuffix)
	if !ok || r.LookupOnly || !lemmaFits(r, w, stem) {
		return "", false
	}
	return stem + r.FormSuffix, true
}

// backward reads a rule from a form to a lemma.
func backward(r *pb.InflectionRule, form string) (string, bool) {
	stem, ok := strings.CutSuffix(form, r.FormSuffix)
	if !ok || stem == "" {
		return "", false
	}
	for _, s := range r.FormNotSuffixes {
		if strings.HasSuffix(form, s) {
			return "", false
		}
	}
	w := stem + r.LemmaSuffix
	return w, lemmaFits(r, w, stem)
}

func lemmaFits(r *pb.InflectionRule, w, stem string) bool {
	if len(w) < int(r.MinLength) {
		return false
	}
	if r.ExcludedPrecedingLetters != "" && (stem == "" || strings.IndexByte(r.ExcludedPrecedingLetters, stem[len(stem)-1]) >= 0) {
		return false
	}
	for _, s := range r.LemmaNotSuffixes {
		if strings.HasSuffix(w, s) {
			return false
		}
	}
	return true
}

// inflect returns the form of kind of lemma w: its own form, else the first
// rule that applies.
func (x *index) inflect(w string, kind pb.FormKind) string {
	if l := x.lemmas[w]; l != nil {
		for _, f := range l.Forms {
			if f.Kind == kind && !f.Variant {
				return f.Text
			}
		}
	}
	for _, r := range x.rules[kind] {
		if f, ok := forward(r, w); ok {
			return f
		}
	}
	return w
}

// Lemma returns the dictionary form of word used as pos: completed ->
// complete, statuses -> status, indices -> index, children -> child.
// Uncountable nouns stay as they are (data, news). An unknown noun gets the
// regular rule (webhooks -> webhook); another unknown word comes back
// lower-cased.
func Lemma(word string, pos PartOfSpeech) string {
	w := strings.ToLower(word)
	if pos == Noun {
		return Singular(w)
	}
	b, _, _ := get().lemma(w, pos)
	return b
}

// Singular returns the singular of a noun.
func Singular(noun string) string {
	w := strings.ToLower(noun)
	if IsUncountable(w) {
		return w
	}
	b, ok, guess := get().lemma(w, Noun)
	if !ok && guess != "" {
		return guess
	}
	return b
}

// IsUncountable reports whether noun has no plural (data, news, series).
func IsUncountable(noun string) bool {
	l := get().lemmas[strings.ToLower(noun)]
	return l != nil && l.Uncountable
}

// IsPlural reports whether noun is a plural form (users, children).
func IsPlural(noun string) bool {
	w := strings.ToLower(noun)
	return !IsUncountable(w) && Singular(w) != w
}

// Plural returns the plural of a noun: statuses, children, people, indexes
// (the Latin indices is read but not written), data stays data.
func Plural(noun string) string {
	w := strings.ToLower(noun)
	if w == "" || IsUncountable(w) || Singular(w) != w {
		return w
	}
	return get().inflect(w, pb.FormKind_FORM_KIND_PLURAL)
}

func verbForm(verb string, kind pb.FormKind) string {
	x := get()
	b, _, _ := x.lemma(strings.ToLower(verb), Verb)
	return x.inflect(b, kind)
}

// PastParticiple returns the past participle: create -> created, write ->
// written, cancel -> canceled.
func PastParticiple(verb string) string { return verbForm(verb, pb.FormKind_FORM_KIND_PAST_PARTICIPLE) }

// Past returns the past tense: write -> wrote.
func Past(verb string) string { return verbForm(verb, pb.FormKind_FORM_KIND_PAST) }

// Gerund returns the present participle: create -> creating, stop ->
// stopping.
func Gerund(verb string) string { return verbForm(verb, pb.FormKind_FORM_KIND_PRESENT_PARTICIPLE) }

// Present returns the third person singular present: create -> creates.
func Present(verb string) string { return verbForm(verb, pb.FormKind_FORM_KIND_THIRD_PERSON) }
