// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
)

// Sorting WordNet's exception lists into kinds of form. The lists give an
// irregular form and its lemma, not which form it is; these rules decide.

type lemmaForm struct {
	lemma string
	form  *pb.Form
}

func form(kind pb.FormKind, text string, variant bool) *pb.Form {
	return &pb.Form{Kind: kind, Text: text, Variant: variant, Source: oewnID}
}

func wordnetForms(d *db) []lemmaForm {
	byBase := map[byte]map[string][]string{}
	var order []exception
	for _, e := range d.exc {
		if byBase[e.pos] == nil {
			byBase[e.pos] = map[string][]string{}
		}
		if len(byBase[e.pos][e.base]) == 0 {
			order = append(order, e)
		}
		byBase[e.pos][e.base] = append(byBase[e.pos][e.base], e.form)
	}
	var out []lemmaForm
	for _, e := range order {
		b, fs := e.base, byBase[e.pos][e.base]
		var forms []*pb.Form
		switch e.pos {
		case 'n':
			for _, f := range fs {
				forms = append(forms, form(pb.FormKind_FORM_KIND_PLURAL, f, !englishIrregular(b, f)))
			}
		case 'v':
			forms = verbForms(b, fs)
		default:
			for _, f := range fs {
				k := pb.FormKind_FORM_KIND_COMPARATIVE
				if strings.HasSuffix(f, "st") {
					k = pb.FormKind_FORM_KIND_SUPERLATIVE
				}
				forms = append(forms, form(k, f, false))
			}
		}
		for _, f := range forms {
			out = append(out, lemmaForm{b, f})
		}
	}
	return out
}

// verbForms sorts the irregular forms of a verb: the past participle (written,
// begun; not ran), the past (wrote), the present participle (writing), with
// American spellings of -l verbs written and British ones kept as variants.
func verbForms(b string, fs []string) []*pb.Form {
	var past []string
	var out []*pb.Form
	doubled := false
	for _, f := range fs {
		switch {
		case strings.HasSuffix(f, "ing"):
			doubled = doubled || f == b+b[len(b)-1:]+"ing"
			out = append(out, spelled(pb.FormKind_FORM_KIND_PRESENT_PARTICIPLE, b, f, "ing")...)
		case strings.HasSuffix(f, "s") && !strings.HasSuffix(b, "s"):
		default:
			past = append(past, f)
		}
	}
	pp := ""
	for _, f := range past { // begun over began, sung over sang
		for _, g := range past {
			if pp == "" && f != g && len(f) == len(g) && strings.Replace(g, "a", "u", 1) == f {
				pp = f
			}
		}
	}
	for _, f := range past { // written, taken, gone, done, been; not ran, began
		if pp == "" && (strings.HasSuffix(f, "n") || strings.HasSuffix(f, "ne")) && !oneVowelApart(b, f) {
			pp = f
		}
	}
	if pp == "" && len(past) == 1 {
		switch f := past[0]; {
		case strings.HasSuffix(f, "ed"): // stopped, cancelled
			out = append(out, spelled(pb.FormKind_FORM_KIND_PAST_PARTICIPLE, b, f, "ed")...)
			return append(out, spelled(pb.FormKind_FORM_KIND_PAST, b, f, "ed")...)
		case oneVowelApart(b, f) && (strings.ContainsAny(b, "uo")): // ran, came
			pp = b
		default: // sent, built, made
			pp = f
		}
	}
	if pp == "" && len(past) == 0 && doubled { // cut, put, set: only cutting is listed
		pp = b
		past = []string{b}
	}
	if pp != "" {
		out = append(out, form(pb.FormKind_FORM_KIND_PAST_PARTICIPLE, pp, false))
	}
	first := true
	for _, f := range past {
		if f == pp && len(past) > 1 {
			continue
		}
		out = append(out, form(pb.FormKind_FORM_KIND_PAST, f, !first))
		first = false
	}
	return out
}

// spelled returns the form, or for an -l verb with an unstressed -el or -al
// ending the American form and the British one as a variant (canceled,
// cancelled). Stressed endings keep the doubled l (compelled, rebelled).
func spelled(kind pb.FormKind, b, f, suffix string) []*pb.Form {
	if f == b+"l"+suffix && (strings.HasSuffix(b, "el") || strings.HasSuffix(b, "al")) && len(b) >= 4 &&
		!strings.HasSuffix(b, "pel") && !strings.HasSuffix(b, "xcel") && !strings.HasSuffix(b, "rebel") {
		return []*pb.Form{form(kind, b+suffix, false), form(kind, f, true)}
	}
	return []*pb.Form{form(kind, f, false)}
}

// englishIrregular reports whether plural is an English-pattern irregular
// plural of base (children, men, leaves, analyses, heroes, feet, mice), as
// opposed to a Latin one (schemata, indices) or an archaic one (brethren),
// which are kept as variants: names use the regular plural.
func englishIrregular(base, plural string) bool {
	cut := func(s string, n int) string { return s[:len(s)-n] }
	switch {
	case strings.HasSuffix(base, "man") && plural == cut(base, 3)+"men",
		strings.HasSuffix(base, "fe") && plural == cut(base, 2)+"ves",
		strings.HasSuffix(base, "f") && plural == cut(base, 1)+"ves",
		strings.HasSuffix(base, "o") && plural == base+"es",
		strings.HasSuffix(base, "is") && plural == cut(base, 2)+"es",
		strings.Contains(base, "oo") && plural == strings.Replace(base, "oo", "ee", 1),
		strings.HasSuffix(base, "ouse") && plural == cut(base, 4)+"ice",
		plural == base+"en" || plural == base+"ren":
		return true
	}
	return false
}

func oneVowelApart(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	diff := 0
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			if !strings.ContainsRune("aeiou", rune(a[i])) || !strings.ContainsRune("aeiou", rune(b[i])) {
				return false
			}
			diff++
		}
	}
	return diff == 1
}
