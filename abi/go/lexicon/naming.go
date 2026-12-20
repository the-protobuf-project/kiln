// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package lexicon

import (
	"slices"
	"strings"

	pb "github.com/the-protobuf-project/kiln/abi/go/lexiconv1"
)

// Request is a name to form: what it names and the name as the source has it.
type Request struct {
	Kind pb.NameKind
	// Name is the source name in any style: createdAt, is_viewer, FindBom.
	Name string
	// Type is the value type of a field.
	Type pb.ValueType
	// Repeated is set for a repeated field.
	Repeated bool
	// Parent is the enum of an enum value.
	Parent string
	// Zero is set for the zero value of an enum.
	Zero bool
	// MethodClass is kiln's aip.method_class of a method ("get", "list",
	// "create", "update", "delete"), or "" for a custom method.
	MethodClass string
}

// Result is a formed name and the ids of the rules that changed it.
type Result struct {
	Name  string
	Rules []string
}

// Name forms a name by the naming rules of the lexicon. It is the reference
// evaluator: abi/testdata/lexicon.json has the cases every evaluator passes.
func Name(r Request) Result {
	x := get()
	words := SplitIdentifier(r.Name)
	var res Result
	for _, rule := range x.naming.Rules {
		if !slices.Contains(rule.Kinds, r.Kind) || len(rule.ValueTypes) > 0 && !slices.Contains(rule.ValueTypes, r.Type) {
			continue
		}
		if j := rule.GetJoin(); j != nil {
			res.Name = join(words, j.Style)
			res.Rules = append(res.Rules, rule.Id)
			continue
		}
		next := x.apply(rule, slices.Clone(words), r)
		if !slices.Equal(next, words) {
			res.Rules = append(res.Rules, rule.Id)
			words = next
		}
	}
	if res.Name == "" {
		res.Name = strings.Join(words, "_")
	}
	return res
}

func (x *index) apply(rule *pb.NamingRule, w []string, r Request) []string {
	if _, ok := rule.Action.(*pb.NamingRule_ParentPrefix); len(w) == 0 && !ok {
		return w
	}
	last := len(w) - 1
	switch a := rule.Action.(type) {
	case *pb.NamingRule_Abbreviate:
		for i, s := range w {
			if p, ok := x.prefer[s]; ok {
				w[i] = p
			}
		}
	case *pb.NamingRule_Lead:
		l := a.Lead
		if len(w) < 2 || !slices.Contains(l.Words, w[0]) {
			return w
		}
		w = w[1:]
		for len(w) > 1 && slices.Contains(l.Then, w[0]) {
			w = w[1:]
		}
		if l.LastWord == pb.WordForm_WORD_FORM_SINGULAR {
			w[len(w)-1] = Singular(w[len(w)-1])
		}
		w = append(w, l.Append...)
	case *pb.NamingRule_Rename:
		for _, s := range w {
			if to, ok := a.Rename.Words[s]; ok {
				return SplitIdentifier(to)
			}
		}
	case *pb.NamingRule_ReplaceWords:
		for i, s := range w {
			p := a.ReplaceWords.Position
			if p == pb.Position_POSITION_FIRST && i != 0 || p == pb.Position_POSITION_LAST && i != last {
				continue
			}
			if to, ok := a.ReplaceWords.Words[s]; ok {
				w[i] = to
			}
		}
	case *pb.NamingRule_DropClass:
		d := a.DropClass
		var kept []string
		for _, s := range w {
			if !x.closed[classKey{classOf[d.WordClass], d.Source}][s] || slices.Contains(d.Keep, s) {
				kept = append(kept, s)
			}
		}
		if len(kept) == 0 {
			kept = w[last:]
		}
		return kept
	case *pb.NamingRule_Suffix:
		s := a.Suffix
		for len(w) > 1 && slices.Contains(s.Strip, w[len(w)-1]) {
			w = w[:len(w)-1]
		}
		if slices.Contains(s.Strip, w[0]) && len(w) == 1 && slices.Equal(s.Words, w) {
			return w
		}
		if s.LastWord == pb.WordForm_WORD_FORM_IMPERATIVE {
			w[len(w)-1] = x.imperative(w[len(w)-1])
		}
		return append(w, s.Words...)
	case *pb.NamingRule_Number:
		if r.Repeated {
			w[last] = Plural(Singular(w[last]))
		} else {
			w[last] = Singular(w[last])
		}
	case *pb.NamingRule_MethodVerb:
		for _, sv := range a.MethodVerb.Standard {
			if sv.MethodClass == r.MethodClass && (w[0] == sv.Verb || slices.Contains(sv.Synonyms, w[0])) {
				w[0] = sv.Verb
				return w
			}
		}
		w[0] = x.imperative(w[0])
	case *pb.NamingRule_ParentPrefix:
		p := SplitIdentifier(r.Parent)
		if len(p) > 0 && (len(w) < len(p) || !slices.Equal(w[:len(p)], p)) {
			w = append(p, w...)
		}
		if z := a.ParentPrefix.ZeroValue; r.Zero && (len(w) < len(z) || !slices.Equal(w[len(w)-len(z):], z)) {
			w = append(w, a.ParentPrefix.ZeroValue...)
		}
	}
	return w
}

// imperative returns the verb a word is a form of (created: create) or names
// the act of (expiration: expire), or the word.
func (x *index) imperative(w string) string {
	if b, ok, _ := x.lemma(w, Verb); ok {
		return b
	}
	if v := first(x.related(pb.RelationKind_RELATION_KIND_VERB, w)); v != "" {
		return v
	}
	return w
}

func join(w []string, style pb.CaseStyle) string {
	switch style {
	case pb.CaseStyle_CASE_STYLE_UPPER_SNAKE:
		return strings.ToUpper(strings.Join(w, "_"))
	case pb.CaseStyle_CASE_STYLE_UPPER_CAMEL:
		var b strings.Builder
		for _, s := range w {
			if s != "" {
				b.WriteString(strings.ToUpper(s[:1]) + s[1:])
			}
		}
		return b.String()
	}
	return strings.Join(w, "_")
}
