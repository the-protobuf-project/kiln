package openapi

import "gopkg.in/yaml.v3"

// value converts a scalar, a list or a mapping that starts at an offset.
func (y *yamlReader) value(n *yaml.Node, start, depth int) *node {
	body := y.content(start)
	switch n.Kind {
	case yaml.SequenceNode:
		out := &node{kind: list}
		end := body
		for _, child := range n.Content {
			item, to := y.node(child, depth+1)
			out.list = append(out.list, item)
			end = max(end, to)
		}
		out.span = y.span(start, y.closing(n, body, end))
		return out
	case yaml.MappingNode:
		keys, end := y.members(n, body, depth)
		return newObject(y.span(start, y.closing(n, body, end)), keys)
	}
	out := &node{kind: text, text: n.Value, span: y.span(start, y.scalarEnd(n, body))}
	switch n.ShortTag() {
	case "!!null":
		out.kind = null
	case "!!bool":
		out.kind = boolean
		var v bool
		if n.Decode(&v) == nil && v {
			out.text = "true"
		}
	case "!!int", "!!float":
		out.kind = number
	}
	return out
}

// members converts the pairs of a mapping that starts at an offset, and
// returns where the last one ends.
func (y *yamlReader) members(n *yaml.Node, end, depth int) ([]member, int) {
	var out, merged []member
	seen := map[string]int{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, from := y.node(n.Content[i], depth+1)
		val, to := y.node(n.Content[i+1], depth+1)
		at := y.offset(n.Content[i].Line, n.Content[i].Column)
		end = max(end, from, to)
		m := member{key: key.text, at: y.span(at, from), span: y.span(at, max(from, to)), val: val}
		switch {
		case key.kind == list || key.kind == object:
			y.fail(CodeSyntax, m.at, "a key must be text")
		case n.Content[i].ShortTag() == "!!merge":
			merged = append(merged, y.merge(val)...)
		default:
			if first, twice := seen[m.key]; twice {
				y.bad = true
				y.rep.duplicate(m, out[first])
				continue
			}
			seen[m.key] = len(out)
			out = append(out, m)
		}
	}
	for _, m := range merged { // what "<<" brings in gives way to what is here
		if _, own := seen[m.key]; !own {
			seen[m.key] = len(out)
			out = append(out, m)
		}
	}
	return out, end
}

// merge returns the members that "<<" brings in: those of a mapping, or of
// several, where the first one counts.
func (y *yamlReader) merge(val *node) []member {
	switch val.kind {
	case object:
		return val.keys
	case list:
		var out []member
		for _, one := range val.list {
			out = append(out, one.keys...)
		}
		return out
	}
	y.fail(CodeSyntax, val.span, "<< takes a mapping")
	return nil
}
