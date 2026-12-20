// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"sort"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
	"google.golang.org/protobuf/encoding/prototext"
)

const oewnID = "oewn-2026"

var classes = map[byte]pb.WordClass{
	'n': pb.WordClass_WORD_CLASS_NOUN,
	'v': pb.WordClass_WORD_CLASS_VERB,
	'a': pb.WordClass_WORD_CLASS_ADJECTIVE,
	'r': pb.WordClass_WORD_CLASS_ADVERB,
}

func readText(curatedPath, namingPath string) (*pb.Lexicon, *pb.NamingRules, error) {
	c, err := os.ReadFile(curatedPath)
	if err != nil {
		return nil, nil, err
	}
	n, err := os.ReadFile(namingPath)
	if err != nil {
		return nil, nil, err
	}
	var lx pb.Lexicon
	var nr pb.NamingRules
	if err := prototext.Unmarshal(c, &lx); err != nil {
		return nil, nil, err
	}
	if err := prototext.Unmarshal(n, &nr); err != nil {
		return nil, nil, err
	}
	return &lx, &nr, nil
}

// build merges the WordNet data with the curated lexicon. Curated forms of a
// kind replace WordNet's of that kind, which stay as variants.
func build(d *db, curated *pb.Lexicon, naming *pb.NamingRules) *pb.Bundle {
	lx := &pb.Lexicon{
		LanguageCode:    curated.LanguageCode,
		Sources:         append([]*pb.Source{{Id: oewnID, Title: "Open English WordNet, 2026 edition (WNDB files)", Url: releaseURL, Sha256: releaseSHA256, License: "CC-BY-4.0 AND WordNet"}}, curated.Sources...),
		ClosedClasses:   curated.ClosedClasses,
		Abbreviations:   curated.Abbreviations,
		InflectionRules: curated.InflectionRules,
		WholeTerms:      curated.WholeTerms,
	}
	lemmas := map[string]*pb.Lemma{}
	get := func(w string) *pb.Lemma {
		l := lemmas[w]
		if l == nil {
			l = &pb.Lemma{Word: w}
			lemmas[w] = l
		}
		return l
	}
	for _, w := range d.words {
		l := get(w)
		for _, pf := range posFiles {
			if ss := d.senses[w][pf.pos]; len(ss) > 0 {
				l.WordClasses = append(l.WordClasses, classes[pf.pos])
				for _, s := range ss {
					l.Senses = append(l.Senses, int32(s))
				}
			}
		}
	}
	for _, s := range d.synsets {
		lx.SynonymGroups = append(lx.SynonymGroups, &pb.SynonymGroup{WordClass: classes[s.pos], Words: s.words})
	}
	for _, f := range wordnetForms(d) {
		if l := lemmas[f.lemma]; l != nil {
			l.Forms = append(l.Forms, f.form)
		}
	}
	for _, cl := range curated.Lemmas {
		mergeLemma(get(cl.Word), cl)
	}
	for _, cc := range curated.ClosedClasses {
		for _, w := range cc.Words {
			l := get(w)
			if !hasClass(l, cc.WordClass) {
				l.WordClasses = append(l.WordClasses, cc.WordClass)
			}
		}
	}
	for _, l := range lemmas {
		lx.Lemmas = append(lx.Lemmas, l)
	}
	sort.Slice(lx.Lemmas, func(i, j int) bool { return lx.Lemmas[i].Word < lx.Lemmas[j].Word })
	lx.Relations = relations(d, lemmas, curated)
	sort.Slice(lx.Abbreviations, func(i, j int) bool { return lx.Abbreviations[i].ShortForm < lx.Abbreviations[j].ShortForm })
	return &pb.Bundle{Lexicons: []*pb.Lexicon{lx}, NamingRules: []*pb.NamingRules{naming}}
}

func mergeLemma(l, cl *pb.Lemma) {
	l.Uncountable = l.Uncountable || cl.Uncountable
	for _, c := range cl.WordClasses {
		if !hasClass(l, c) {
			l.WordClasses = append(l.WordClasses, c)
		}
	}
	for _, f := range cl.Forms {
		for _, old := range l.Forms {
			if old.Kind == f.Kind && old.Text != f.Text {
				old.Variant = true
			}
		}
		l.Forms = append(l.Forms, f)
	}
	sort.SliceStable(l.Forms, func(i, j int) bool { return l.Forms[i].Kind < l.Forms[j].Kind })
}

func hasClass(l *pb.Lemma, c pb.WordClass) bool {
	for _, x := range l.WordClasses {
		if x == c {
			return true
		}
	}
	return false
}
