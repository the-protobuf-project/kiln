// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"sort"
	"strings"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
)

// relations ranks WordNet's derivation and antonym links into the relations
// of the lexicon, preferred target first, and adds the curated ones.
func relations(d *db, lemmas map[string]*pb.Lemma, curated *pb.Lexicon) []*pb.Relation {
	senses := func(w string, c byte) int { return len(d.senses[w][c]) }
	verbsOf, nounsOf := map[string][]link{}, map[string][]link{}
	for k, n := range d.derivs {
		verbsOf[k[0]] = append(verbsOf[k[0]], link{k[1], n})
		nounsOf[k[1]] = append(nounsOf[k[1]], link{k[0], n})
	}
	var out []*pb.Relation
	add := func(kind pb.RelationKind, w, t, src string) {
		if t != "" {
			out = append(out, &pb.Relation{Kind: kind, Word: w, Target: t, Source: src})
		}
	}
	for _, w := range d.words {
		if senses(w, 'n') > 0 {
			v := closest(w, verbsOf[w], nil)
			if v == "" && senses(w, 'v') > 0 {
				v = w // search, update: the noun is the verb
			}
			add(pb.RelationKind_RELATION_KIND_VERB, w, v, oewnID)
		}
		if senses(w, 'v') > 0 {
			n := closest(w, nounsOf[w], func(c string) bool { return !isAgent(c) })
			if senses(w, 'n') > 0 && senses(w, 'n') >= senses(n, 'n') {
				n = w // update, control: the verb is the noun
			}
			add(pb.RelationKind_RELATION_KIND_ACTION_NOUN, w, n, oewnID)
			stem := strings.TrimSuffix(w, "e")
			agent := closest(w, nounsOf[w], func(c string) bool {
				return isAgent(c) && strings.HasPrefix(c, stem) && len(c) <= len(stem)+3
			})
			add(pb.RelationKind_RELATION_KIND_AGENT, w, agent, oewnID)
		}
	}
	ants := map[string][]string{}
	for a := range d.antonyms {
		ants[a.a] = append(ants[a.a], a.b)
		ants[a.b] = append(ants[a.b], a.a)
	}
	total := func(w string) int { return len(lemmas[w].GetSenses()) }
	for _, w := range d.words {
		ts := dedupe(ants[w])
		sort.SliceStable(ts, func(i, j int) bool {
			if total(ts[i]) != total(ts[j]) {
				return total(ts[i]) > total(ts[j]) // the common opposite first
			}
			return ts[i] < ts[j]
		})
		for _, t := range ts {
			add(pb.RelationKind_RELATION_KIND_ANTONYM, w, t, oewnID)
		}
	}
	// Abbreviations of single words get their expansion's opposites: min, max.
	short := map[string]string{}
	for _, a := range curated.Abbreviations {
		if !strings.Contains(a.Expansion, " ") {
			short[a.Expansion] = a.ShortForm
		}
	}
	for _, a := range curated.Abbreviations {
		for _, t := range dedupe(ants[a.Expansion]) {
			if s, ok := short[t]; ok {
				add(pb.RelationKind_RELATION_KIND_ANTONYM, a.ShortForm, s, a.Source)
			}
		}
	}
	out = append(out, curated.Relations...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Word < out[j].Word
	})
	return out
}

type link struct {
	to string
	n  int
}

func isAgent(w string) bool {
	for _, s := range []string{"or", "er", "ar", "ist", "ee"} {
		if strings.HasSuffix(w, s) {
			return true
		}
	}
	return false
}

// closest picks, of the linked words that pass keep, the one sharing the
// longest prefix with w (at least 3 letters), then the most linked sense
// pairs, then the first in byte order.
func closest(w string, links []link, keep func(string) bool) string {
	best, bp, bn := "", -1, -1
	for _, k := range links {
		if keep != nil && !keep(k.to) {
			continue
		}
		p := 0
		for p < len(w) && p < len(k.to) && w[p] == k.to[p] {
			p++
		}
		if p < 3 && p < len(w) {
			continue
		}
		if p > bp || p == bp && (k.n > bn || k.n == bn && k.to < best) {
			best, bp, bn = k.to, p, k.n
		}
	}
	return best
}

func dedupe(s []string) []string {
	sort.Strings(s)
	var out []string
	for i, w := range s {
		if i == 0 || w != s[i-1] {
			out = append(out, w)
		}
	}
	return out
}
