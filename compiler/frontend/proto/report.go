package proto

import (
	"bytes"
	"sort"
	"strings"
	"sync"

	"github.com/bufbuild/protocompile/ast"
	"github.com/bufbuild/protocompile/reporter"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The diagnostic codes this package reports.
const (
	// CodeInput is an input that cannot be read or lies outside every import path.
	CodeInput = "proto::input"
	// CodeSyntax is text the parser could not read as the proto language.
	CodeSyntax = "proto::syntax"
	// CodeInvalid is a file that parses but breaks a rule checked on one
	// file alone, such as a duplicate field number.
	CodeInvalid = "proto::invalid"
	// CodeUnresolvedImport is an import that no import path provides.
	CodeUnresolvedImport = "proto::unresolved-import"
	// CodeImport is an imported file that exists but could not be read.
	CodeImport = "proto::import"
	// CodeImportCycle is a file that imports itself, directly or through others.
	CodeImportCycle = "proto::import-cycle"
	// CodeLink is an error found while linking: an unknown type, a name
	// defined twice, an option that does not exist or has a bad value.
	CodeLink = "proto::link"
	// CodeNoSyntax is the warning for a file with no syntax or edition statement.
	CodeNoSyntax = "proto::no-syntax"
	// CodeUnusedImport is the warning for an import nothing in the file uses.
	CodeUnusedImport = "proto::unused-import"
	// CodeWarning is any other warning from the compiler.
	CodeWarning = "proto::warning"
	// CodeInternal is a failure inside the compiler itself.
	CodeInternal = "proto::internal"
)

// report buffers diagnostics so they can be deduplicated and handed to the
// sink in a fixed order. It is safe for concurrent use.
type report struct {
	set  *source.Set
	mu   sync.Mutex
	seen map[string]bool
	list []diag.Diagnostic
}

// newReport returns an empty report whose spans are resolved against set.
func newReport(set *source.Set) *report {
	return &report{set: set, seen: map[string]bool{}}
}

// add stores d unless an equal diagnostic is already stored. The same file
// can be compiled more than once, so repeats are expected.
func (r *report) add(d diag.Diagnostic) {
	key := d.Code + "\x00" + d.Span.String() + "\x00" + d.Message
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.seen[key] {
		r.seen[key] = true
		r.list = append(r.list, d)
	}
}

// flush sends the diagnostics to sink in order and reports whether any of
// them is an error.
func (r *report) flush(sink diag.Sink) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	sort.SliceStable(r.list, func(i, j int) bool {
		a, b := r.list[i], r.list[j]
		switch {
		case a.Span.File != b.Span.File:
			return a.Span.File < b.Span.File
		case a.Span.Start.Offset != b.Span.Start.Offset:
			return a.Span.Start.Offset < b.Span.Start.Offset
		case a.Code != b.Code:
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
	failed := false
	for _, d := range r.list {
		failed = failed || d.Severity == diag.Error
		sink.Report(d)
	}
	return failed
}

// span converts a protocompile span. protocompile counts a tab as up to
// eight columns and a multi-byte character as one, while source.Pos counts
// bytes, so positions are rebuilt from byte offsets when the file is known.
//
// The end of a protocompile span has the column after the last character
// but the offset of the last byte itself, unless the span is empty. The
// offset is moved one byte on to make the span half-open.
func (r *report) span(s ast.SourceSpan) source.Span {
	start, end := s.Start(), s.End()
	out := source.Span{File: start.Filename}
	if start.Line <= 0 {
		return out // protocompile knows the file but not the place
	}
	endOffset := end.Offset
	if end.Line != start.Line || end.Col != start.Col {
		endOffset++
	}
	f := r.set.Get(start.Filename)
	if f != nil && start.Offset == 0 && (start.Line > 1 || start.Col > 1) {
		// A span taken from source code info has lines and columns only.
		// Its columns are protocompile's, so they are off on a line with
		// tabs or multi-byte characters before the span.
		out.Start, out.End = f.At(start.Line, start.Col), f.At(end.Line, end.Col)
		return out
	}
	// protocompile skips a byte order mark and counts offsets after it.
	shift := 0
	if f != nil && bytes.HasPrefix(f.Content, []byte("\xef\xbb\xbf")) {
		shift = 3
	}
	if f != nil && endOffset+shift <= len(f.Content) && endOffset >= start.Offset {
		out.Start, out.End = f.Pos(start.Offset+shift), f.Pos(endOffset+shift)
		return out
	}
	out.Start = source.Pos{Line: start.Line, Col: start.Col, Offset: start.Offset}
	out.End = source.Pos{Line: end.Line, Col: end.Col, Offset: endOffset}
	return out
}

// reporter returns a protocompile reporter that stores each error under the
// code errCode(err) and each warning under warningCode(err). It never asks
// the compiler to stop, so one run reports as much as it can.
func (r *report) reporter(errCode func(error) string) reporter.Reporter {
	return reporter.NewReporter(
		func(err reporter.ErrorWithPos) error {
			r.add(diag.New(errCode(err), diag.Error, r.span(err), "%s", err.Unwrap().Error()))
			return nil
		},
		func(err reporter.ErrorWithPos) {
			r.add(r.deletable(diag.New(warningCode(err), diag.Warning, r.span(err), "%s", err.Unwrap().Error())))
		},
	)
}

// deletable returns d with the edit that deletes the statement it points at,
// when d is about an unused import.
func (r *report) deletable(d diag.Diagnostic) diag.Diagnostic {
	if f := r.set.Get(d.Span.File); d.Code == CodeUnusedImport && f != nil && strings.HasPrefix(f.Text(d.Span), "import") {
		return d.WithSuggestion(diag.Replace("delete it", f.Whole(d.Span), "", diag.MachineApplicable))
	}
	return d
}

// fixed returns a function that gives every error the same code.
func fixed(code string) func(error) string {
	return func(error) string { return code }
}
