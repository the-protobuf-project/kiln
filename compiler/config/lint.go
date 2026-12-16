package config

import "gopkg.in/yaml.v3"

// lint reads the levels of the lint section. A level is a word, or a mapping
// with level and reason.
func (p *parser) lint(n *yaml.Node) []LintLevel {
	if n.Kind != yaml.MappingNode {
		p.bad(n, "lint must be a mapping of rules to levels")
		return nil
	}
	var out []LintLevel
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, v := n.Content[i], n.Content[i+1]
		l := LintLevel{Rule: key.Value, Span: p.span(key)}
		switch v.Kind {
		case yaml.ScalarNode:
			l.Level = v.Value
		case yaml.MappingNode:
			p.pairs(v, "a lint level", []string{"level", "reason"}, func(name string, v *yaml.Node) {
				switch {
				case v.Kind != yaml.ScalarNode:
					p.bad(v, "%s must be text", name)
				case name == "level":
					l.Level = v.Value
				default:
					l.Reason = v.Value
				}
			})
		default:
			p.bad(v, "the level of %s must be a word, or a mapping with level and reason", key.Value)
			continue
		}
		out = append(out, l)
	}
	return out
}
