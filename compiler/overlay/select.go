package overlay

import (
	"path"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Select returns the nodes of kind that selector matches, in module order.
// KindInvalid means a fact about any kind of node: a glob then matches
// messages, fields, enums, enum values, services and methods.
func Select(m *ir.Module, selector string, kind ir.Kind) []ir.Ref {
	if strings.Contains(selector, "/") && kind != ir.KindFile {
		return resource(m, selector, kind)
	}
	kinds := []ir.Kind{kind}
	if kind == ir.KindInvalid {
		kinds = []ir.Kind{ir.KindMessage, ir.KindField, ir.KindEnum, ir.KindEnumValue, ir.KindService, ir.KindMethod}
	}
	var out []ir.Ref
	for _, k := range kinds {
		for i := range m.Count(k) {
			r := ir.Ref{Kind: k, Index: uint32(i)}
			name := m.Node(r).Name
			matched := false
			if k == ir.KindFile {
				matched, _ = path.Match(selector, name)
			} else if k != ir.KindResource {
				matched = glob(strings.Split(selector, "."), strings.Split(name, "."))
			}
			if matched {
				out = append(out, r)
			}
		}
	}
	return out
}

// resource selects by resource type: the resource itself, or its message
// when the fact is about messages.
func resource(m *ir.Module, typ string, kind ir.Kind) []ir.Ref {
	r, ok := m.Resource(typ)
	if !ok {
		return nil
	}
	switch kind {
	case ir.KindResource, ir.KindInvalid:
		return []ir.Ref{r}
	case ir.KindMessage:
		if msg := m.Resources[r.Index].Message; !msg.IsZero() {
			return []ir.Ref{msg}
		}
	}
	return nil
}

// glob reports whether the name elements match the pattern elements. A
// pattern element of ** matches any number of name elements; any other is
// matched against one name element with path.Match, so * and ? work inside
// it.
func glob(pattern, name []string) bool {
	if len(pattern) == 0 {
		return len(name) == 0
	}
	if pattern[0] == "**" {
		for skip := 0; skip <= len(name); skip++ {
			if glob(pattern[1:], name[skip:]) {
				return true
			}
		}
		return false
	}
	if len(name) == 0 {
		return false
	}
	if ok, _ := path.Match(pattern[0], name[0]); !ok {
		return false
	}
	return glob(pattern[1:], name[1:])
}
