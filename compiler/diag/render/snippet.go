package render

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// mark is a span to underline: the primary span of a diagnostic, drawn
// with carets, or a secondary label, drawn with dashes and its message.
type mark struct {
	span    source.Span
	msg     string
	primary bool
}

// sourced reports whether the line s starts on can be read from f.
func sourced(f *source.File, s source.Span) bool {
	return f != nil && s.Start.IsValid() && s.Start.Line <= f.LineCount()
}

// snippets prints the location and source lines of d: the file of the
// primary span first, then each other file that a label points into.
func (p *printer) snippets(d diag.Diagnostic, style string) {
	var marks []mark
	if d.Span.File != "" {
		marks = append(marks, mark{span: d.Span, primary: true})
	}
	for _, l := range d.Labels {
		if l.Span.File == "" {
			p.trailer("note", l.Message)
			continue
		}
		marks = append(marks, mark{span: l.Span, msg: l.Message})
	}
	done := map[string]bool{}
	for _, first := range marks {
		file := first.span.File
		if done[file] {
			continue
		}
		done[file] = true
		var group []mark
		for _, m := range marks {
			if m.span.File == file {
				group = append(group, m)
			}
		}
		if first.primary {
			p.arrow("-->", first.span.String())
		} else {
			p.arrow(":::", first.span.String())
		}
		p.group(p.set.Get(file), group, style)
	}
}

// group prints the marks of one file. Marks on lines that f has are drawn
// under their lines, in line order. A label that cannot be drawn, because
// the file is not in the set or the line is past its end, is printed as
// "= file:line:col: message" so its message is not lost.
func (p *printer) group(f *source.File, marks []mark, style string) {
	var shown, loose []mark
	for _, m := range marks {
		if sourced(f, m.span) {
			shown = append(shown, m)
		} else if !m.primary {
			loose = append(loose, m)
		}
	}
	sort.SliceStable(shown, func(i, j int) bool {
		a, b := shown[i], shown[j]
		if a.span.Start.Line != b.span.Start.Line {
			return a.span.Start.Line < b.span.Start.Line
		}
		if a.primary != b.primary {
			return a.primary
		}
		return a.span.Start.Col < b.span.Start.Col
	})
	prev := 0
	for _, m := range shown {
		n := m.span.Start.Line
		if prev == 0 {
			p.row("", "|", "")
		}
		if n != prev {
			p.gap(f, prev, n)
			p.source(n, f.Line(n))
			prev = n
		}
		p.underline(f.Line(n), m, style)
	}
	for _, m := range loose {
		p.row("", "=", m.span.String()+": "+m.msg)
	}
}

// gap prints what stands between two shown lines: the line itself when
// exactly one was skipped, and "..." when more were.
func (p *printer) gap(f *source.File, prev, next int) {
	switch {
	case prev == 0 || next <= prev+1:
	case next == prev+2:
		p.source(prev+1, f.Line(prev+1))
	default:
		p.line(p.paint(blue, "..."))
	}
}

// source prints source line n with its number in the gutter.
func (p *printer) source(n int, text string) {
	shown, _ := expand(text, p.tab)
	p.row(strconv.Itoa(n), "|", shown)
}

// underline prints the row that marks m under its line. A span that runs
// past the line is marked to the end of the line and followed by the
// number of further lines it covers.
func (p *printer) underline(text string, m mark, style string) {
	_, cols := expand(text, p.tab)
	start, end := m.span.Start, m.span.End
	a := min(max(start.Col-1, 0), len(text))
	b, more := a, 0
	switch {
	case end.Line == start.Line:
		b = end.Col - 1
	case end.Line > start.Line:
		b = len(text)
		more = end.Line - start.Line
		if end.Col <= 1 {
			more-- // the span stops before the first byte of its last line
		}
	}
	b = min(max(b, a), len(text))
	from, to := cols[a], cols[b]
	if to <= from {
		to = from + 1
	}
	ch := "-"
	if m.primary {
		ch = "^"
	} else {
		style = blue
	}
	out := strings.Repeat(" ", from) + p.paint(style, strings.Repeat(ch, to-from))
	if t := tail(m.msg, more); t != "" {
		out += " " + p.paint(style, t)
	}
	p.row("", "|", out)
}

// tail returns the text that follows an underline: the label message, and
// how many more lines the span covers when it covers any.
func tail(msg string, more int) string {
	note := ""
	switch {
	case more == 1:
		note = "and 1 more line"
	case more > 1:
		note = fmt.Sprintf("and %d more lines", more)
	}
	switch {
	case msg == "":
		return note
	case note == "":
		return msg
	}
	return msg + " (" + note + ")"
}

// gutterWidth returns the number of digits in the largest line number
// that d prints.
func (p *printer) gutterWidth(d diag.Diagnostic, plans [][]hunk) int {
	last := 1
	see := func(s source.Span) {
		if sourced(p.set.Get(s.File), s) {
			last = max(last, s.Start.Line)
		}
	}
	see(d.Span)
	for _, l := range d.Labels {
		see(l.Span)
	}
	for _, plan := range plans {
		for _, h := range plan {
			last = max(last, h.first+len(h.lines)-1)
		}
	}
	return len(strconv.Itoa(last))
}
