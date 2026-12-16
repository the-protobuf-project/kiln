package config

import (
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Accept is a breaking change that is meant.
type Accept struct {
	// Break is the code of the change, with or without "kiln::breaking::".
	Break     string
	BreakSpan source.Span
	// Node is the full name of what breaks, as the old version has it.
	Node     string
	NodeSpan source.Span
	// Reason says why the change is meant. It is never blank.
	Reason string
}

// against reads the accept list of the against section. A list that is empty
// is fine: --fix leaves one when it deletes the last entry.
func (p *parser) against(n *yaml.Node) []Accept {
	if n.Kind != yaml.MappingNode {
		p.bad(n, "against must be a mapping with accept")
		return nil
	}
	var out []Accept
	p.pairs(n, "against", []string{"accept"}, func(_ string, v *yaml.Node) {
		if null(v) {
			return
		}
		if v.Kind != yaml.SequenceNode {
			p.bad(v, "accept must be a list of breaking changes")
			return
		}
		for _, item := range v.Content {
			out = append(out, p.accept(item))
		}
	})
	return out
}

// accept reads one entry. All of its settings are required.
func (p *parser) accept(item *yaml.Node) Accept {
	var a Accept
	if item.Kind != yaml.MappingNode {
		p.bad(item, "an accepted break is a mapping with break, node and reason")
		return a
	}
	known := []string{"break", "node", "reason"}
	seen := map[string]bool{}
	p.pairs(item, "an accepted break", known, func(key string, v *yaml.Node) {
		switch {
		case seen[key]:
			p.bad(v, "%s is set twice", key)
		case v.Kind != yaml.ScalarNode || null(v) || strings.TrimSpace(v.Value) == "":
			p.bad(v, "%s must be text, and not blank", key)
		case key == "break":
			a.Break, a.BreakSpan = v.Value, p.span(v)
		case key == "node" && strings.ContainsAny(v.Value, "*?"):
			p.bad(v, "node must be one full name; a pattern would accept breaks that nobody looked at")
		case key == "node":
			a.Node, a.NodeSpan = v.Value, p.span(v)
		default:
			a.Reason = v.Value
		}
		seen[key] = true
	})
	for _, key := range known {
		if !seen[key] {
			p.bad(item, "an accepted break needs a %s", key)
		}
	}
	return a
}

// null reports whether n is a value that was left out, or null.
func null(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null" }
