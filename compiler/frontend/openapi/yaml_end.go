package openapi

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// The YAML library says where a node starts and not where it ends. What is
// here finds the end in the text. It never reads outside of it, and text that
// is not as expected ends the node early.

// at returns the byte at i, or 0 past the end.
func (y *yamlReader) at(i int) byte {
	if i < 0 || i >= len(y.src) {
		return 0
	}
	return y.src[i]
}

// blank reports whether b is white space.
func blank(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }

// skip returns the offset of the first thing after i that is no white space
// and no comment.
func (y *yamlReader) skip(i int) int {
	for i < len(y.src) {
		switch {
		case blank(y.src[i]):
			i++
		case y.src[i] == '#' && (i == 0 || blank(y.src[i-1])):
			i = y.eol(i)
		default:
			return i
		}
	}
	return i
}

// eol returns where the line that i is on ends.
func (y *yamlReader) eol(i int) int {
	for i < len(y.src) && y.src[i] != '\n' {
		i++
	}
	return i
}

// content returns where the value of a node starts, after its anchor and tag.
func (y *yamlReader) content(i int) int {
	for c := y.at(i); c == '&' || c == '!'; c = y.at(i) {
		for i < len(y.src) && !blank(y.src[i]) {
			i++
		}
		after := i
		if i = y.skip(i); i >= len(y.src) {
			return after
		}
	}
	return i
}

// closing returns the end of a list or a mapping: after its bracket, or where
// its last element ends when it has none.
func (y *yamlReader) closing(n *yaml.Node, body, end int) int {
	want := map[byte]byte{'[': ']', '{': '}'}[y.at(body)]
	if n.Style&yaml.FlowStyle == 0 || want == 0 {
		return end
	}
	for i := max(end, body+1); i < len(y.src); i++ {
		i = y.skip(i)
		switch y.at(i) {
		case want:
			return i + 1
		case ',', ':', '?':
		default:
			return end
		}
	}
	return end
}

// scalarEnd returns where the scalar n ends, whose value starts at i.
func (y *yamlReader) scalarEnd(n *yaml.Node, i int) int {
	switch {
	case n.Style&yaml.DoubleQuotedStyle != 0:
		return y.quoted(i, '"')
	case n.Style&yaml.SingleQuotedStyle != 0:
		return y.quoted(i, '\'')
	case n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		return y.block(n.Value, i)
	}
	return y.plain(n.Value, i)
}

// quoted returns the end of the string in quotes at i.
func (y *yamlReader) quoted(i int, quote byte) int {
	for j := i + 1; j < len(y.src); j++ {
		switch {
		case quote == '"' && y.src[j] == '\\':
			j++
		case y.src[j] != quote:
		case quote == '\'' && y.at(j+1) == quote:
			j++ // two of them stand for one
		default:
			return j + 1
		}
	}
	return i
}

// plain returns the end of the text at i that says value without quotes. It
// can go over several lines, which are joined with a space.
func (y *yamlReader) plain(value string, i int) int {
	for v := 0; v < len(value); {
		if !blank(value[v]) {
			if y.at(i) != value[v] {
				return i
			}
			v, i = v+1, i+1
			continue
		}
		for v < len(value) && blank(value[v]) {
			v++
		}
		for blank(y.at(i)) {
			i++
		}
	}
	return i
}

// block returns the end of the text after the | or > at i: that of the last
// line that is indented like its first one and is not empty.
func (y *yamlReader) block(value string, i int) int {
	// line returns the indent of the line at from, and where its text ends.
	line := func(from int) (indent, end int) {
		for y.at(from+indent) == ' ' {
			indent++
		}
		return indent, from + len(strings.TrimRight(string(y.src[from:y.eol(from)]), " \t\r"))
	}
	_, end := line(i)
	first := strings.TrimLeft(value, "\n")
	if strings.TrimSpace(first) == "" {
		return end
	}
	// The first line can be indented more than the text is.
	extra := len(first) - len(strings.TrimLeft(first, " "))
	want := -1
	for at := y.eol(i) + 1; at < len(y.src); at = y.eol(at) + 1 {
		indent, to := line(at)
		if to <= at+indent {
			continue // an empty line
		}
		if want < 0 {
			want = max(indent-extra, 0)
		}
		if indent < want {
			break
		}
		end = to
	}
	return end
}
