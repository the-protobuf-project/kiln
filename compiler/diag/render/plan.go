package render

import (
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// segment is the byte range [from, to) of inserted text in one line.
type segment struct{ from, to int }

// hunk is a run of lines as they read after the edits of a suggestion.
type hunk struct {
	file string
	// first is the number of the first line, counted in the file as it
	// is before any edit.
	first int
	lines []string
	// marks holds, for each line, the text the edits put there.
	marks [][]segment
}

// change is an edit resolved to byte offsets and lines in its file.
type change struct {
	from, to   int // byte offsets of the replaced text
	first, end int // lines that from and to are on
	text       string
}

// plan works out what s changes: for each file in the set that it edits,
// in the order s names them, the lines its edits touch as they read
// afterwards. Edits to files that are not in the set are left out, as is an
// edit that overlaps an earlier one.
func (p *printer) plan(s diag.Suggestion) []hunk {
	var out []hunk
	done := map[string]bool{}
	for _, e := range s.Edits {
		file := e.Span.File
		f := p.set.Get(file)
		if f == nil || done[file] {
			continue
		}
		done[file] = true
		var changes []change
		for _, e := range s.Edits {
			if e.Span.File == file && e.Span.Start.IsValid() {
				changes = append(changes, resolve(f, e))
			}
		}
		sort.SliceStable(changes, func(i, j int) bool { return changes[i].from < changes[j].from })
		for i := 0; i < len(changes); {
			j, end := i+1, changes[i].to
			group := []change{changes[i]}
			for ; j < len(changes) && changes[j].first <= group[len(group)-1].end; j++ {
				if changes[j].from >= end {
					group = append(group, changes[j])
					end = changes[j].to
				}
			}
			out = append(out, apply(f, group))
			i = j
		}
	}
	return out
}

// resolve turns e into a change. Offsets are worked out from the line and
// column of the span, the same numbers the snippet is drawn from, and are
// clamped to the file.
func resolve(f *source.File, e diag.Edit) change {
	from := f.At(e.Span.Start.Line, max(e.Span.Start.Col, 1)).Offset
	to := from
	if e.Span.End.IsValid() {
		to = max(from, f.At(e.Span.End.Line, max(e.Span.End.Col, 1)).Offset)
	}
	return change{from: from, to: to, first: f.Pos(from).Line, end: f.Pos(to).Line, text: e.NewText}
}

// apply returns the hunk for changes, which are sorted, do not overlap and
// touch one unbroken run of lines.
func apply(f *source.File, changes []change) hunk {
	first, last := changes[0].first, changes[len(changes)-1].end
	pos := f.At(first, 1).Offset
	stop := f.At(last, 1).Offset + len(f.Line(last))
	var text strings.Builder
	var added []segment
	for _, c := range changes {
		text.Write(f.Content[pos:c.from])
		from := text.Len()
		text.WriteString(c.text)
		added = append(added, segment{from, text.Len()})
		pos = c.to
	}
	text.Write(f.Content[pos:max(pos, stop)])
	h := hunk{file: f.Path, first: first, lines: strings.Split(text.String(), "\n")}
	start := 0
	for _, line := range h.lines {
		var marks []segment
		for _, s := range added {
			from, to := max(s.from, start), min(s.to, start+len(line))
			if from < to {
				marks = append(marks, segment{from - start, to - start})
			}
		}
		h.marks = append(h.marks, marks)
		start += len(line) + 1
	}
	return h
}
