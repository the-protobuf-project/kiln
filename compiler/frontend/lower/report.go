package lower

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Report passes diagnostics on. It gives each one only once, since a part of
// the input can be looked at in several places, and counts what is dropped,
// to report each such thing once at the end.
type Report struct {
	sink   diag.Sink
	seen   map[string]bool
	failed bool
	drops  []*dropped
	byText map[string]*dropped
	// dropped and unsupported are the codes of the front end for what the
	// graph has no place for, and for what it holds otherwise.
	dropped, unsupported string
}

// dropped is one thing that the graph has no place for.
type dropped struct {
	code string
	text string
	at   source.Span // the first place
	n    int
}

// NewReport returns a Report that passes diagnostics to sink, with the codes
// that Drop and Unsupported report with.
func NewReport(sink diag.Sink, droppedCode, unsupportedCode string) *Report {
	return &Report{sink: sink, seen: map[string]bool{}, byText: map[string]*dropped{}, dropped: droppedCode, unsupported: unsupportedCode}
}

// Add reports d unless it has been.
func (r *Report) Add(d diag.Diagnostic) {
	key := fmt.Sprint(d.Code, d.Span, d.Message)
	if r.seen[key] {
		return
	}
	r.seen[key] = true
	r.failed = r.failed || d.Severity == diag.Error
	r.sink.Report(d)
}

// Failed reports whether an error was reported.
func (r *Report) Failed() bool { return r.failed }

// Errorf reports an error.
func (r *Report) Errorf(code string, at source.Span, format string, args ...any) {
	r.Add(diag.New(code, diag.Error, at, format, args...))
}

// Unsupported reports something that the graph holds as instead.
func (r *Report) Unsupported(at source.Span, instead, format string, args ...any) {
	d := diag.New(r.unsupported, diag.Warning, at, format, args...)
	if instead != "" {
		d = d.WithNote("the API graph has %s here", instead)
	}
	r.Add(d)
}

// Drop counts something that is not in the graph. what names it.
func (r *Report) Drop(at source.Span, what string) {
	r.Count(r.dropped, at, "the API graph has no place for "+what)
}

// Count reports message at the end: once, at the first place.
func (r *Report) Count(code string, at source.Span, message string) {
	place := fmt.Sprint(message, at)
	if r.seen[place] {
		return
	}
	r.seen[place] = true
	d := r.byText[message]
	if d == nil {
		d = &dropped{code: code, text: message, at: at}
		r.byText[message] = d
		r.drops = append(r.drops, d)
	} else if at.File < d.at.File || at.File == d.at.File && at.Start.Before(d.at.Start) {
		d.at = at
	}
	d.n++
}

// Flush reports what was counted, and returns whether there was an error.
func (r *Report) Flush() bool {
	for _, one := range r.drops {
		d := diag.New(one.code, diag.Note, one.at, "%s", one.text)
		if one.code == r.unsupported {
			d.Severity = diag.Warning
		}
		if one.n > 1 {
			d = d.WithNote("this is the first of %d places", one.n)
		}
		r.Add(d)
	}
	return r.failed
}
