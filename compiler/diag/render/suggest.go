package render

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// suggestion prints s: a "help:" line with its message, and with its
// applicability in brackets unless the edits are machine-applicable, then
// each line the edits touch as it would read afterwards, with the new text
// underlined by tildes.
//
// Lines are numbered from the first line of each hunk as the file stands
// now. A hunk in a file other than primary, the file of the diagnostic, is
// introduced by a "::: file" line. Edits to files that are not in the set
// are not shown.
func (p *printer) suggestion(s diag.Suggestion, hunks []hunk, primary string) {
	msg := s.Message
	if msg == "" {
		msg = "suggested change"
	}
	if s.Applicability != diag.MachineApplicable {
		msg += " (" + s.Applicability.String() + ")"
	}
	p.line(p.paint(bold, "help") + ": " + msg)
	file := ""
	for i, h := range hunks {
		switch {
		case h.file != file && h.file != primary:
			p.arrow(":::", h.file)
			p.row("", "|", "")
		case i == 0 || h.file != file:
			p.row("", "|", "")
		default:
			p.line(p.paint(blue, "..."))
		}
		file = h.file
		for j, text := range h.lines {
			p.source(h.first+j, text)
			if row := p.added(text, h.marks[j]); row != "" {
				p.row("", "|", row)
			}
		}
	}
}

// added returns the row of tildes that underlines marks in text, or ""
// when there is nothing to underline.
func (p *printer) added(text string, marks []segment) string {
	_, cols := expand(text, p.tab)
	var row strings.Builder
	col := 0
	for _, m := range marks {
		from, to := cols[m.from], cols[m.to]
		if to <= from {
			continue
		}
		row.WriteString(strings.Repeat(" ", from-col))
		row.WriteString(p.paint(green, strings.Repeat("~", to-from)))
		col = to
	}
	return row.String()
}
