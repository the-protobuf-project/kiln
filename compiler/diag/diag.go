// Package diag defines diagnostics: the errors, warnings and notes that
// kiln and its plugins report, in the style of rustc.
//
// A Diagnostic has a stable code, a severity, a primary span, optional
// secondary labels, notes, a help line and suggestions. A Suggestion carries
// the edits that would fix the problem and an Applicability that tells tools
// whether the edits may be applied without a person reviewing them.
//
// Diagnostics are values. The With methods return modified copies so a
// diagnostic can be built in one expression:
//
//	out.Report(diag.New("core::0140::lower-snake", diag.Warning, span,
//		"field %q should be lower_snake_case", name).
//		WithSuggestion(diag.Replace("rename it", span, fixed, diag.MachineApplicable)))
package diag

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Severity orders diagnostics by how much they matter.
type Severity uint8

const (
	// Note is information that needs no action.
	Note Severity = iota
	// Warning is a problem that does not fail the build.
	Warning
	// Error is a problem that fails the build.
	Error
)

// String returns "note", "warning" or "error".
func (s Severity) String() string {
	switch s {
	case Note:
		return "note"
	case Warning:
		return "warning"
	default:
		return "error"
	}
}

// Applicability says how safe a suggestion is to apply automatically.
type Applicability uint8

const (
	// MachineApplicable edits are correct as written; kiln --fix applies them.
	MachineApplicable Applicability = iota
	// MaybeIncorrect edits are probably right but need a person to check;
	// kiln --fix=unsafe applies them.
	MaybeIncorrect
	// HasPlaceholders edits contain text a person must replace, such as a comment to write.
	HasPlaceholders
	// Unspecified edits carry no claim about correctness.
	Unspecified
)

// String returns the rustc name of a, for example "machine-applicable".
func (a Applicability) String() string {
	return [...]string{"machine-applicable", "maybe-incorrect", "has-placeholders", "unspecified"}[a]
}

// Edit replaces the text in Span with NewText. An empty span inserts.
type Edit struct {
	Span    source.Span
	NewText string
}

// Suggestion is one way to fix a diagnostic.
type Suggestion struct {
	Message       string
	Edits         []Edit
	Applicability Applicability
}

// Label marks a secondary span with a short message.
type Label struct {
	Span    source.Span
	Message string
}

// Diagnostic is one reported problem.
type Diagnostic struct {
	// Code is stable and namespaced, for example "core::0131::request-name-field"
	// or "kiln::redundant-annotation".
	Code     string
	Severity Severity
	Message  string
	Span     source.Span
	Labels   []Label
	Notes    []string
	Help     string
	// URL is where the rule behind the diagnostic is documented, or "".
	URL         string
	Suggestions []Suggestion
}

// New returns a diagnostic with a formatted message.
func New(code string, sev Severity, span source.Span, format string, args ...any) Diagnostic {
	return Diagnostic{Code: code, Severity: sev, Span: span, Message: fmt.Sprintf(format, args...)}
}

// WithLabel returns d with a secondary label added.
func (d Diagnostic) WithLabel(span source.Span, msg string) Diagnostic {
	d.Labels = append(append([]Label(nil), d.Labels...), Label{Span: span, Message: msg})
	return d
}

// WithNote returns d with a formatted note added.
func (d Diagnostic) WithNote(format string, args ...any) Diagnostic {
	d.Notes = append(append([]string(nil), d.Notes...), fmt.Sprintf(format, args...))
	return d
}

// WithHelp returns d with its help line set.
func (d Diagnostic) WithHelp(format string, args ...any) Diagnostic {
	d.Help = fmt.Sprintf(format, args...)
	return d
}

// WithSuggestion returns d with s added.
func (d Diagnostic) WithSuggestion(s Suggestion) Diagnostic {
	d.Suggestions = append(append([]Suggestion(nil), d.Suggestions...), s)
	return d
}

// Replace returns a suggestion with one edit that replaces span with text.
func Replace(msg string, span source.Span, text string, a Applicability) Suggestion {
	return Suggestion{Message: msg, Edits: []Edit{{Span: span, NewText: text}}, Applicability: a}
}

// Error formats d on one line as "file:line:col: severity[code]: message",
// so a Diagnostic can be returned as an error.
func (d Diagnostic) Error() string {
	return fmt.Sprintf("%s: %s[%s]: %s", d.Span, d.Severity, d.Code, d.Message)
}
