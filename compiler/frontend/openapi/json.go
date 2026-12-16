package openapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// jsonReader turns text that is known to be valid JSON into nodes. The YAML
// reader would take most JSON, but not every escape.
type jsonReader struct {
	file *source.File
	src  []byte
	i    int
	rep  *report
	bad  bool
}

// readJSON reads a JSON file. Problems are reported to rep, and then the
// result is nil.
func readJSON(f *source.File, rep *report) *node {
	r := &jsonReader{file: f, src: f.Content, rep: rep}
	if !utf8.Valid(f.Content) {
		rep.Errorf(CodeSyntax, source.Span{File: f.Path}, "the file is not UTF-8 text")
		return nil
	}
	// Editors on Windows often start a file with a byte order mark, which
	// YAML allows and JSON may skip. Spans still count it.
	if bytes.HasPrefix(f.Content, bom) {
		r.i = len(bom)
	}
	var all json.RawMessage
	if err := json.Unmarshal(f.Content[r.i:], &all); err != nil {
		at := len(r.src)
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			at = min(max(r.i+int(syntax.Offset)-1, 0), at)
		}
		rep.Errorf(CodeSyntax, r.span(at, min(at+1, len(r.src))), "this is not valid JSON: %v", err)
		return nil
	}
	n := r.value(0)
	if r.bad {
		return nil
	}
	return n
}

// bom is the byte order mark of UTF-8.
var bom = []byte("\xef\xbb\xbf")

// span returns the span between two offsets.
func (r *jsonReader) span(from, to int) source.Span {
	return source.Span{File: r.file.Path, Start: r.file.Pos(from), End: r.file.Pos(to)}
}

// next skips white space and the character over, and returns the byte after
// them, or 0 at the end.
func (r *jsonReader) next(over byte) byte {
	for r.i < len(r.src) && (blank(r.src[r.i]) || r.src[r.i] == over) {
		r.i++
	}
	if r.i == len(r.src) {
		return 0
	}
	return r.src[r.i]
}

// value reads one value.
func (r *jsonReader) value(depth int) *node {
	c := r.next(' ')
	start := r.i
	if depth > maxDepth {
		if !r.bad {
			r.rep.Errorf(CodeSyntax, r.span(start, start), "the file is nested more than %d levels deep", maxDepth)
		}
		r.bad, r.i = true, len(r.src)
		return &node{}
	}
	switch c {
	case '{':
		r.i++
		keys := r.members(depth)
		return newObject(r.span(start, r.i), keys)
	case '[':
		r.i++
		out := &node{kind: list}
		for c := r.next(','); c != ']' && c != 0; c = r.next(',') {
			out.list = append(out.list, r.value(depth+1))
		}
		r.i = min(r.i+1, len(r.src))
		out.span = r.span(start, r.i)
		return out
	case '"':
		value := r.string()
		return &node{kind: text, text: value, span: r.span(start, r.i)}
	}
	for r.i < len(r.src) && !blank(r.src[r.i]) && r.src[r.i] != ',' && r.src[r.i] != ']' && r.src[r.i] != '}' {
		r.i++
	}
	out := &node{kind: number, text: string(r.src[start:r.i]), span: r.span(start, r.i)}
	switch out.text {
	case "null":
		out.kind = null
	case "true", "false":
		out.kind = boolean
	}
	return out
}

// members reads the members of an object up to its closing brace.
func (r *jsonReader) members(depth int) []member {
	var out []member
	seen := map[string]int{}
	for c := r.next(','); c != '}' && c != 0; c = r.next(',') {
		start := r.i
		m := member{key: r.string()}
		m.at = r.span(start, r.i)
		r.next(':')
		m.val = r.value(depth + 1)
		m.span = r.span(start, r.i)
		if first, twice := seen[m.key]; twice {
			r.bad = true
			r.rep.duplicate(m, out[first])
			continue
		}
		seen[m.key] = len(out)
		out = append(out, m)
	}
	r.i = min(r.i+1, len(r.src))
	return out
}

// string reads a string in quotes.
func (r *jsonReader) string() string {
	start := r.i
	for r.i++; r.i < len(r.src) && r.src[r.i] != '"'; r.i++ {
		if r.src[r.i] == '\\' {
			r.i++
		}
	}
	r.i = min(r.i+1, len(r.src))
	var out string
	if json.Unmarshal(r.src[start:r.i], &out) != nil {
		return string(r.src[start:r.i])
	}
	return out
}
