// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"bytes"
	"strconv"
	"strings"
)

// links collects the lexical derivation (+) and antonym (!) pointers between
// kept words.
func links(d *db, all map[key]*synset, ids map[key]int, lemmas map[string]bool) {
	for k, ss := range all {
		if _, ok := ids[k]; !ok {
			continue
		}
		for _, p := range ss.ptrs {
			if p.src == 0 || (p.sym != "+" && p.sym != "!") {
				continue
			}
			to := all[p.to]
			if to == nil || p.src > len(ss.words) || p.tgt > len(to.words) {
				continue
			}
			a, b := ss.words[p.src-1], to.words[p.tgt-1]
			if !lemmas[a] || !lemmas[b] || a == b {
				continue
			}
			switch {
			case p.sym == "+" && k.pos == 'n' && p.to.pos == 'v':
				d.derivs[[2]string{a, b}]++
			case p.sym == "+" && k.pos == 'v' && p.to.pos == 'n':
				d.derivs[[2]string{b, a}]++
			case p.sym == "!" && k.pos == p.to.pos:
				if b < a {
					a, b = b, a
				}
				d.antonyms[antonym{k.pos, a, b}] = true
			}
		}
	}
}

func parseData(b []byte, pos byte, all map[key]*synset) error {
	return eachLine(b, func(f []string) error {
		off, err := strconv.Atoi(f[0])
		if err != nil {
			return err
		}
		wc, err := strconv.ParseInt(f[3], 16, 32)
		if err != nil {
			return err
		}
		i := 4
		ss := &synset{}
		for n := 0; n < int(wc); n++ {
			w := f[i]
			if j := strings.IndexByte(w, '('); j > 0 { // adjective marker: (a), (p), (ip)
				w = w[:j]
			}
			ss.words = append(ss.words, w)
			i += 2
		}
		pc, err := strconv.Atoi(f[i])
		if err != nil {
			return err
		}
		i++
		for n := 0; n < pc; n++ {
			o, err := strconv.Atoi(f[i+1])
			if err != nil {
				return err
			}
			st, err := strconv.ParseUint(f[i+3], 16, 16)
			if err != nil {
				return err
			}
			tp := f[i+2][0]
			if tp == 's' {
				tp = 'a'
			}
			ss.ptrs = append(ss.ptrs, pointer{sym: f[i], to: key{tp, o}, src: int(st >> 8), tgt: int(st & 0xff)})
			i += 4
		}
		all[key{pos, off}] = ss
		return nil
	})
}

func parseExc(b []byte, pos byte, d *db) error {
	return eachLine(b, func(f []string) error {
		if len(f) < 2 || !keepForm(f[0]) {
			return nil
		}
		for _, base := range f[1:] {
			if keepForm(base) {
				d.exc = append(d.exc, exception{pos, f[0], base})
			}
		}
		return nil
	})
}

// eachLine calls fn with the fields of each line before the gloss, skipping
// the licence header (lines that start with a space).
func eachLine(b []byte, fn func([]string) error) error {
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == ' ' {
			continue
		}
		if i := strings.Index(line, " | "); i >= 0 {
			line = line[:i]
		}
		if err := fn(strings.Fields(line)); err != nil {
			return err
		}
	}
	return sc.Err()
}

func contains(s []string, w string) bool {
	for _, x := range s {
		if x == w {
			return true
		}
	}
	return false
}

func containsKey(s []key, k key) bool {
	for _, x := range s {
		if x == k {
			return true
		}
	}
	return false
}
