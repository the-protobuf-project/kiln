package proto

import (
	"context"
	"strings"

	nextreport "github.com/bufbuild/protocompile/experimental/report"
	"github.com/bufbuild/protocompile/experimental/report/rtags"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// place returns the span d points at.
func (r *report) place(d nextreport.Diagnostic) source.Span {
	s := d.Primary()
	if s.IsZero() {
		return source.Span{File: d.File()}
	}
	f := r.set.Get(s.File.Path())
	if f == nil {
		return source.Span{File: s.File.Path()}
	}
	return source.Span{File: f.Path, Start: f.Pos(s.Start), End: f.Pos(s.End)}
}

// next stores a diagnostic of the second compiler. syntax says that parsing
// alone found it.
func (r *report) next(d nextreport.Diagnostic, syntax bool) {
	severity := diag.Error
	if d.Level() > nextreport.Warning {
		return // a remark
	} else if d.Level() == nextreport.Warning {
		severity = diag.Warning
	}
	out := diag.New(nextCode(d, severity, syntax), severity, r.place(d), "%s", d.Message())
	for _, note := range d.Notes() {
		out = out.WithNote("%s", note)
	}
	if help := d.Help(); len(help) > 0 {
		out = out.WithHelp("%s", strings.Join(help, "; "))
	}
	r.add(r.deletable(out))
}

// nextCode returns the code for d. Few diagnostics of the second compiler
// have a tag, so some are told by the fixed start of their message.
func nextCode(d nextreport.Diagnostic, severity diag.Severity, syntax bool) string {
	switch {
	case d.Level() < nextreport.Error:
		return CodeInternal
	case d.Is(rtags.UnusedImport):
		return CodeUnusedImport
	case strings.HasPrefix(d.Message(), "missing `syntax` declaration"):
		return CodeNoSyntax
	case severity == diag.Warning:
		return CodeWarning
	case syntax:
		return CodeSyntax
	case strings.HasPrefix(d.Message(), "imported file does not exist"):
		return CodeUnresolvedImport
	case strings.HasPrefix(d.Message(), "could not open imported file"):
		return CodeImport
	case isCycle(d):
		return CodeImportCycle
	}
	return CodeLink
}

// isCycle reports whether d says that files import each other.
func isCycle(d nextreport.Diagnostic) bool {
	return strings.HasPrefix(d.Message(), "detected cyclic import")
}

// stopped handles an error that ended a run of the second compiler: it
// returns the context's error, and reports any other.
func (r *report) stopped(ctx context.Context, file string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.add(diag.New(CodeInternal, diag.Error, source.Span{File: file}, "%v", err))
	return nil
}
