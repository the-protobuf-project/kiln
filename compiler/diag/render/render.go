// Package render writes diagnostics to a terminal in the style of rustc.
//
// Each diagnostic is a header line with its severity, code and message, the
// place it points at, the source line with the span underlined, then its
// notes, help and suggestions:
//
//	warning[core::0140::lower-snake]: field "displayName" should be lower_snake_case
//	  --> library/v1/book.proto:12:10
//	   |
//	12 |   string displayName = 2;
//	   |          ^^^^^^^^^^^
//	   = note: field names are lower_snake_case
//	help: rename it
//	   |
//	12 |   string display_name = 2;
//	   |          ~~~~~~~~~~~~
//
// Source lines come from a source.Set. A span whose file is not in the set
// is rendered with its header and location only.
package render

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Options controls how diagnostics are rendered. The zero value renders
// plain text with tabs expanded to four columns.
type Options struct {
	// Color turns on ANSI colours: red for errors, yellow for warnings,
	// blue for notes, and a bold header. See UseColor.
	Color bool
	// TabWidth is the distance between tab stops. Zero or less means 4.
	TabWidth int
}

// Write renders ds to w in order, with a blank line after each diagnostic
// and the Summary line last. Source lines are read from set, which may be
// nil. Nothing is written when ds is empty.
//
// The output is built in memory and written with one call to w.Write, whose
// error is returned.
func Write(w io.Writer, set *source.Set, ds []diag.Diagnostic, opts Options) error {
	p := &printer{set: set, color: opts.Color, tab: opts.TabWidth, linked: map[string]bool{}}
	if p.tab <= 0 {
		p.tab = 4
	}
	for _, d := range ds {
		p.diagnostic(d)
		p.buf.WriteByte('\n')
	}
	if s := Summary(ds); s != "" {
		p.line(s)
	}
	_, err := w.Write(p.buf.Bytes())
	return err
}

// Summary counts ds by severity and returns a line such as
// "1 note, 2 warnings, 1 error". Severities with no diagnostics are left
// out, and the result is "" when ds is empty.
func Summary(ds []diag.Diagnostic) string {
	var counts [3]int
	for _, d := range ds {
		counts[min(d.Severity, diag.Error)]++
	}
	var parts []string
	for sev, n := range counts {
		if n == 0 {
			continue
		}
		part := fmt.Sprintf("%d %s", n, diag.Severity(sev))
		if n > 1 {
			part += "s"
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

// printer holds the state of one Write call.
type printer struct {
	buf   bytes.Buffer
	set   *source.Set
	color bool
	tab   int
	// linked holds the URLs that were printed.
	linked map[string]bool
	// gutter is the width of the line-number column of the diagnostic
	// being printed.
	gutter int
}

// diagnostic prints one diagnostic without the blank line that follows it.
func (p *printer) diagnostic(d diag.Diagnostic) {
	plans := make([][]hunk, len(d.Suggestions))
	for i, s := range d.Suggestions {
		plans[i] = p.plan(s)
	}
	p.gutter = p.gutterWidth(d, plans)
	style := severityStyle(d.Severity)
	head := d.Severity.String()
	if d.Code != "" {
		head += "[" + d.Code + "]"
	}
	p.line(p.paint(style, head) + p.paint(bold, ": "+d.Message))
	p.snippets(d, style)
	for _, n := range d.Notes {
		p.trailer("note", n)
	}
	if d.Help != "" {
		p.trailer("help", d.Help)
	}
	if d.URL != "" && !p.linked[d.URL] {
		// Once is enough: the same rule often reports many problems.
		p.linked[d.URL] = true
		p.trailer("help", "see "+d.URL)
	}
	for i, s := range d.Suggestions {
		p.suggestion(s, plans[i], d.Span.File)
	}
}

// line prints s and a newline.
func (p *printer) line(s string) {
	p.buf.WriteString(s)
	p.buf.WriteByte('\n')
}

// row prints a line that starts with the gutter: num right-aligned in the
// line-number column, then sep, then text if there is any.
func (p *printer) row(num, sep, text string) {
	out := p.paint(blue, fmt.Sprintf("%*s %s", p.gutter, num, sep))
	if text != "" {
		out += " " + text
	}
	p.line(out)
}

// arrow prints a location line, "--> loc" for the primary file and
// "::: loc" for any other, so that it ends where the gutter bar stands.
func (p *printer) arrow(mark, loc string) {
	p.line(strings.Repeat(" ", p.gutter) + p.paint(blue, mark) + " " + loc)
}

// trailer prints a "= kind: text" line below a snippet.
func (p *printer) trailer(kind, text string) {
	p.row("", "=", p.paint(bold, kind)+": "+text)
}
