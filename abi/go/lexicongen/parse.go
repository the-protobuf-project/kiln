// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"sort"
	"strconv"
)

// posFiles maps a WNDB part-of-speech letter to its file suffix.
var posFiles = []struct {
	pos  byte
	name string
}{{'n', "noun"}, {'v', "verb"}, {'a', "adj"}, {'r', "adv"}}

type key struct {
	pos byte
	off int
}

type pointer struct {
	sym      string
	to       key
	src, tgt int // 1-based word numbers; 0 means the whole synset
}

type synset struct {
	words []string // written forms, adjective markers removed
	ptrs  []pointer
}

// db is the part of the release the lexicon keeps.
type db struct {
	words    []string                  // sorted kept lemmas
	senses   map[string]map[byte][]int // lemma -> pos -> synset ids, sense order
	synsets  []kept
	derivs   map[[2]string]int // (noun, verb) -> number of linked sense pairs
	antonyms map[antonym]bool
	exc      []exception
}

type kept struct {
	pos   byte
	words []string
}

type antonym struct {
	pos  byte
	a, b string
}

type exception struct {
	pos        byte
	form, base string
}

// keepForm says whether a written form is a single lower-case word. Proper
// nouns (Paris), multi-word expressions (set_up) and symbols are dropped:
// identifiers are made of single words.
func keepForm(w string) bool {
	if w == "" || w[0] < 'a' || w[0] > 'z' {
		return false
	}
	for i := 0; i < len(w); i++ {
		c := w[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '\'') {
			return false
		}
	}
	return true
}

func parse(files map[string][]byte) (*db, error) {
	all := map[key]*synset{}
	for _, pf := range posFiles {
		if err := parseData(files["data."+pf.name], pf.pos, all); err != nil {
			return nil, fmt.Errorf("data.%s: %w", pf.name, err)
		}
	}
	d := &db{senses: map[string]map[byte][]int{}, derivs: map[[2]string]int{}, antonyms: map[antonym]bool{}}
	ids := map[key]int{}
	var order []key
	type sense struct {
		lemma string
		pos   byte
		keys  []key
	}
	var senses []sense
	for _, pf := range posFiles {
		err := eachLine(files["index."+pf.name], func(f []string) error {
			lemma := f[0]
			if !keepForm(lemma) {
				return nil
			}
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return err
			}
			p, err := strconv.Atoi(f[3])
			if err != nil {
				return err
			}
			offs := f[4+p+2:]
			if len(offs) != n {
				return fmt.Errorf("%s: %d offsets, want %d", lemma, len(offs), n)
			}
			s := sense{lemma: lemma, pos: pf.pos}
			for _, o := range offs {
				off, err := strconv.Atoi(o)
				if err != nil {
					return err
				}
				k := key{pf.pos, off}
				ss := all[k]
				if ss == nil {
					return fmt.Errorf("%s: no synset %s", lemma, o)
				}
				if !contains(ss.words, lemma) || containsKey(s.keys, k) {
					continue // a proper noun only (Paris), or listed twice
				}
				s.keys = append(s.keys, k)
				if _, ok := ids[k]; !ok {
					ids[k] = -1
					order = append(order, k)
				}
			}
			if len(s.keys) > 0 {
				senses = append(senses, s)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("index.%s: %w", pf.name, err)
		}
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].pos != order[j].pos {
			return order[i].pos < order[j].pos
		}
		return order[i].off < order[j].off
	})
	lemmas := map[string]bool{}
	for _, s := range senses {
		lemmas[s.lemma] = true
	}
	for i, k := range order {
		ids[k] = i
		var ws []string
		for _, w := range all[k].words {
			if lemmas[w] && !contains(ws, w) {
				ws = append(ws, w)
			}
		}
		d.synsets = append(d.synsets, kept{pos: k.pos, words: ws})
	}
	for _, s := range senses {
		m := d.senses[s.lemma]
		if m == nil {
			m = map[byte][]int{}
			d.senses[s.lemma] = m
		}
		for _, k := range s.keys {
			m[s.pos] = append(m[s.pos], ids[k])
		}
	}
	for w := range d.senses {
		d.words = append(d.words, w)
	}
	sort.Strings(d.words)
	links(d, all, ids, lemmas)
	for _, pf := range posFiles {
		if err := parseExc(files[pf.name+".exc"], pf.pos, d); err != nil {
			return nil, fmt.Errorf("%s.exc: %w", pf.name, err)
		}
	}
	return d, nil
}
