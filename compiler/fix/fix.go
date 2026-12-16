// Package fix applies the suggestions of diagnostics.
//
// It works on copies in memory. A round applies every suggestion that may be
// applied and does not touch the same text as another, and then compiles and
// lints the result. A round that makes anything worse is undone and repeated
// with fewer suggestions until the one to blame is found and set aside. Files
// are written only at the end, by Result.Write, so a file on disk never holds
// an edit that was not compiled.
package fix

import (
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// State is what checking the files found.
type State struct {
	Diagnostics []diag.Diagnostic
	// Sources holds the text that was checked.
	Sources *source.Set
	// Editable says whether the file at a path may be changed. The files
	// that are only imported belong to somebody else.
	Editable func(path string) bool
}

// Check compiles and lints the files as they are with the text of some
// replaced. replace is keyed by path as in source.File. It returns an error
// when they do not compile.
type Check func(replace map[string][]byte) (*State, error)

// Skipped is a suggestion that was tried and undone.
type Skipped struct {
	Diagnostic diag.Diagnostic
	// Why says what it made worse.
	Why string
}

// Result is what Run did.
type Result struct {
	// Fixed lists the diagnostics whose suggestion was applied.
	Fixed []diag.Diagnostic
	// Skipped lists the ones whose suggestion was undone.
	Skipped []Skipped

	before *source.Set
	after  map[string][]byte
}

// Run fixes what check finds. The suggestions that are MachineApplicable are
// applied, and with unsafe also the ones that are MaybeIncorrect. The error
// is the one check returned for the files as they are.
func Run(check Check, unsafe bool) (*Result, error) {
	now, err := check(nil)
	if err != nil {
		return nil, err
	}
	res := &Result{before: now.Sources, after: map[string][]byte{}}
	tried := map[string]bool{}
	for {
		todo := pick(now, unsafe, tried)
		if len(todo) == 0 {
			return res, nil
		}
		for {
			after := apply(now.Sources, res.after, todo)
			next, err := check(after)
			why := ""
			if err != nil {
				why = "the result does not compile"
			} else {
				why = worse(now.Diagnostics, next.Diagnostics)
			}
			if why == "" {
				now, res.after = next, after
				for _, c := range todo {
					res.Fixed = append(res.Fixed, c.from)
				}
				break
			}
			if len(todo) == 1 {
				tried[todo[0].key()] = true
				res.Skipped = append(res.Skipped, Skipped{todo[0].from, why})
				break
			}
			todo = todo[:len(todo)/2]
		}
	}
}

// worse says what is worse in after than in before, or "" when nothing is.
// There must be fewer diagnostics, and no more of any one code. Messages are
// not compared: they hold names, and a fix may change a name.
func worse(before, after []diag.Diagnostic) string {
	count := map[string]int{}
	for _, d := range before {
		count[d.Code]++
	}
	for _, d := range after {
		if count[d.Code]--; count[d.Code] < 0 {
			return "it causes " + d.Code + ": " + d.Message
		}
	}
	if len(after) >= len(before) {
		return "it does not solve the problem"
	}
	return ""
}
