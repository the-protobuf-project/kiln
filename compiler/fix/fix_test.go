package fix

import (
	"errors"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// words is a Check over the one file "a", which starts as text. Each word
// "bad" is a problem that "good" solves; "worst" cannot be solved without
// breaking something; "maybe" is a problem with an unsafe fix.
func words(text string, calls *int) Check {
	return func(replace map[string][]byte) (*State, error) {
		*calls++
		if t, ok := replace["a"]; ok {
			text = string(t)
		}
		if strings.Contains(text, "broken") {
			return nil, errors.New("does not compile")
		}
		f := source.NewFile("a", []byte(text))
		set := source.NewSet()
		set.Add(f)
		s := &State{Sources: set, Editable: func(p string) bool { return p == "a" }}
		for _, w := range []struct {
			word, to string
			a        diag.Applicability
		}{{"bad", "good", diag.MachineApplicable}, {"worst", "broken", diag.MachineApplicable},
			{"loop", "worse worse", diag.MachineApplicable}, {"worse", "", diag.HasPlaceholders}, {"maybe", "sure", diag.MaybeIncorrect}} {
			for at := 0; ; {
				i := strings.Index(text[at:], w.word)
				if i < 0 {
					break
				}
				span := source.Span{File: "a", Start: f.Pos(at + i), End: f.Pos(at + i + len(w.word))}
				s.Diagnostics = append(s.Diagnostics, diag.New("t::"+w.word, diag.Warning, span, "%s", w.word).
					WithSuggestion(diag.Replace("fix", span, w.to, w.a)))
				at += i + len(w.word)
			}
		}
		return s, nil
	}
}

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
		unsafe         bool
		fixed, skipped int
	}{
		{"nothing to do", "fine", "fine", false, 0, 0},
		{"all at once", "bad bad\nbad", "good good\ngood", false, 3, 0},
		{"one does not compile", "bad\nworst\nbad", "good\nworst\ngood", false, 2, 1},
		{"one makes it worse", "loop bad", "loop good", false, 1, 1},
		{"unsafe is asked for", "bad maybe", "good maybe", false, 1, 0},
		{"unsafe", "bad maybe", "good sure", true, 2, 0},
		{"placeholders are left", "worse", "worse", true, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			res, err := Run(words(tc.in, &calls), tc.unsafe)
			if err != nil {
				t.Fatal(err)
			}
			got := tc.in
			if text, ok := res.after["a"]; ok {
				got = string(text)
			}
			if got != tc.want || len(res.Fixed) != tc.fixed || len(res.Skipped) != tc.skipped {
				t.Errorf("got %q, %d fixed, skipped %v", got, len(res.Fixed), res.Skipped)
			}
			if changed := len(res.Files()) == 1; changed != (tc.in != tc.want) {
				t.Errorf("files that changed: %v", res.Files())
			}
			if calls > 12 {
				t.Errorf("checked %d times", calls)
			}
		})
	}
	calls := 0
	if _, err := Run(words("broken", &calls), false); err == nil {
		t.Error("input that does not compile is not an error")
	}
}

func TestClash(t *testing.T) {
	edit := func(from, to int, text string) diag.Edit {
		return diag.Edit{Span: source.Span{File: "a", Start: source.Pos{Offset: from}, End: source.Pos{Offset: to}}, NewText: text}
	}
	for _, tc := range []struct {
		name string
		a, b diag.Edit
		want bool
	}{
		{"apart", edit(0, 2, "x"), edit(3, 4, "y"), false},
		{"side by side", edit(0, 2, "x"), edit(2, 4, "y"), false},
		{"overlap", edit(0, 3, "x"), edit(2, 4, "y"), true},
		{"same insertion", edit(2, 2, "x"), edit(2, 2, "x"), false},
		{"two insertions in one place", edit(2, 2, "x"), edit(2, 2, "y"), true},
		{"insertion inside", edit(0, 4, "x"), edit(2, 2, "y"), true},
		{"insertion at the end", edit(0, 2, "x"), edit(2, 2, "y"), false},
	} {
		taken := map[string][]diag.Edit{"a": {tc.a}}
		if got := clash(taken, []diag.Edit{tc.b}); got != tc.want {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
}
