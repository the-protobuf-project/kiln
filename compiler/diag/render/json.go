package render

import (
	"encoding/json"
	"io"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The types below are the JSON output of Google's api-linter, so a tool that
// reads that reads this. Fields it does not have come last.
type jsonFile struct {
	Path     string        `json:"file_path"`
	Problems []jsonProblem `json:"problems"`
}

type jsonProblem struct {
	Message    string       `json:"message"`
	Suggestion string       `json:"suggestion,omitempty"`
	Location   jsonLocation `json:"location"`
	RuleID     string       `json:"rule_id"`
	RuleURI    string       `json:"rule_doc_uri"`

	Severity string    `json:"severity"`
	Notes    []string  `json:"notes,omitempty"`
	Help     string    `json:"help,omitempty"`
	Fixes    []jsonFix `json:"fixes,omitempty"`
}

type jsonLocation struct {
	Start jsonPos `json:"start_position"`
	End   jsonPos `json:"end_position"`
	Path  string  `json:"path"`
}

// jsonPos counts from one, and the end is the last character, not the one
// after it.
type jsonPos struct {
	Line   int `json:"line_number"`
	Column int `json:"column_number"`
}

type jsonFix struct {
	Message       string     `json:"message"`
	Applicability string     `json:"applicability"`
	Edits         []jsonEdit `json:"edits"`
}

// jsonEdit replaces the bytes from Start up to End.
type jsonEdit struct {
	Path  string `json:"path"`
	Start int    `json:"start_offset"`
	End   int    `json:"end_offset"`
	Text  string `json:"text"`
}

// WriteJSON writes ds to w as JSON: a list of files, each with its problems,
// in the order of ds. An empty list is written when ds is empty.
func WriteJSON(w io.Writer, _ *source.Set, ds []diag.Diagnostic) error {
	out := []jsonFile{}
	for _, d := range ds {
		if n := len(out); n == 0 || out[n-1].Path != d.Span.File {
			out = append(out, jsonFile{Path: d.Span.File})
		}
		file := &out[len(out)-1]
		file.Problems = append(file.Problems, problem(d))
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// problem returns d as JSON shows it.
func problem(d diag.Diagnostic) jsonProblem {
	p := jsonProblem{
		Message: d.Message, RuleID: d.Code, RuleURI: d.URL, Severity: d.Severity.String(), Notes: d.Notes, Help: d.Help,
		Location: jsonLocation{
			Path:  d.Span.File,
			Start: jsonPos{d.Span.Start.Line, d.Span.Start.Col},
			End:   jsonPos{d.Span.End.Line, max(d.Span.End.Col-1, 0)},
		},
	}
	for _, s := range d.Suggestions {
		fix := jsonFix{Message: s.Message, Applicability: s.Applicability.String()}
		for _, e := range s.Edits {
			fix.Edits = append(fix.Edits, jsonEdit{e.Span.File, e.Span.Start.Offset, e.Span.End.Offset, e.NewText})
		}
		p.Fixes = append(p.Fixes, fix)
		if s.Applicability <= diag.MaybeIncorrect && len(s.Edits) == 1 && s.Edits[0].Span == d.Span && p.Suggestion == "" {
			p.Suggestion = s.Edits[0].NewText
		}
	}
	return p
}
