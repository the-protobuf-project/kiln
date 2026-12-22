package config

import (
	"regexp"
	"strconv"

	"gopkg.in/yaml.v3"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Parse reads the content of a kiln.yaml. path names it in diagnostics.
// The text is added to sources when sources is not nil. Problems are
// reported to out; if there is any, Parse returns false.
func Parse(path string, data []byte, sources *source.Set, out diag.Sink) (*File, bool) {
	return parse(source.NewFile(path, data), sources, out)
}

// parse is Parse for a file that has been read.
func parse(f *source.File, sources *source.Set, out diag.Sink) (*File, bool) {
	p := &parser{file: f, out: out, ok: true}
	if sources != nil {
		sources.Add(f)
	}
	cfg := &File{Path: f.Path}
	var doc yaml.Node
	if err := yaml.Unmarshal(f.Content, &doc); err != nil {
		p.syntax(err)
		return nil, false
	}
	if len(doc.Content) == 0 {
		return cfg, true // an empty file
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		p.bad(root, "the file must be a mapping of settings")
		return nil, false
	}
	p.pairs(root, "the file", []string{"edition", "overlay", "lint", "against", "builtins"}, func(key string, v *yaml.Node) {
		switch key {
		case "edition":
			if v.Decode(&cfg.Edition) != nil || cfg.Edition < 0 {
				p.bad(v, "edition must be a year, such as 2026")
			}
		case "overlay":
			cfg.Overlay = p.overlay(v)
		case "lint":
			cfg.Lint = p.lint(v)
		case "against":
			cfg.Accept = p.against(v)
		case "builtins":
			cfg.Builtins = p.builtins(v)
		}
	})
	return cfg, p.ok
}

// parser carries the file and the sink through one parse.
type parser struct {
	file *source.File
	out  diag.Sink
	ok   bool
}

// span returns where n was written. For a scalar it covers the text.
func (p *parser) span(n *yaml.Node) source.Span {
	start := p.file.At(n.Line, n.Column)
	end := start
	if n.Kind == yaml.ScalarNode && n.Style == 0 {
		end = p.file.At(n.Line, n.Column+len(n.Value))
	}
	return source.Span{File: p.file.Path, Start: start, End: end}
}

// bad reports a value of the wrong shape.
func (p *parser) bad(n *yaml.Node, format string, args ...any) {
	p.ok = false
	p.out.Report(diag.New(CodeBadValue, diag.Error, p.span(n), format, args...))
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// syntax reports a YAML error at the line the YAML library names.
func (p *parser) syntax(err error) {
	span := source.Span{File: p.file.Path}
	if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
		line, _ := strconv.Atoi(m[1])
		span.Start = p.file.At(line, 1)
	}
	p.ok = false
	p.out.Report(diag.New(CodeSyntax, diag.Error, span, "the configuration is not valid YAML: %v", err))
}

// pairs calls each for every key of the mapping n that is in known, and
// reports the others and the ones that are there twice, since only one of the
// two would count. what names the mapping in the message.
func (p *parser) pairs(n *yaml.Node, what string, known []string, each func(key string, v *yaml.Node)) {
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, v := n.Content[i], n.Content[i+1]
		found := false
		for _, k := range known {
			found = found || k == key.Value
		}
		if !found {
			p.ok = false
			d := diag.New(CodeUnknownKey, diag.Error, p.span(key), "%s has no setting %q", what, key.Value)
			p.out.Report(d.WithHelp("it may hold: %s", join(known)))
			continue
		}
		if seen[key.Value] {
			p.bad(v, "%s is set twice", key.Value)
			continue
		}
		seen[key.Value] = true
		each(key.Value, v)
	}
}

// join lists words separated by commas.
func join(words []string) string {
	out := ""
	for i, w := range words {
		if i > 0 {
			out += ", "
		}
		out += w
	}
	return out
}

// overlay reads the list of overlay rules.
func (p *parser) overlay(n *yaml.Node) []Rule {
	if n.Kind != yaml.SequenceNode {
		p.bad(n, "overlay must be a list of rules")
		return nil
	}
	var rules []Rule
	for _, item := range n.Content {
		if item.Kind != yaml.MappingNode {
			p.bad(item, "an overlay rule is a mapping with match and set")
			continue
		}
		var rule Rule
		p.pairs(item, "an overlay rule", []string{"match", "set"}, func(key string, v *yaml.Node) {
			switch {
			case key == "match" && v.Kind == yaml.ScalarNode && v.Value != "":
				rule.Match, rule.MatchSpan = v.Value, p.span(v)
			case key == "match":
				p.bad(v, "match must be a name glob or a resource type")
			case v.Kind != yaml.MappingNode:
				p.bad(v, "set must be a mapping of fact keys to values")
			default:
				rule.Set = p.settings(v)
			}
		})
		if rule.Match == "" {
			p.bad(item, "an overlay rule needs a match")
			continue
		}
		rules = append(rules, rule)
	}
	return rules
}

// settings reads the facts one rule sets.
func (p *parser) settings(n *yaml.Node) []Setting {
	var out []Setting
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, v := n.Content[i], n.Content[i+1]
		s := Setting{Key: key.Value, Span: p.span(v)}
		if v.Kind != yaml.ScalarNode || v.Decode(&s.Value) != nil || s.Value == nil {
			p.bad(v, "the value of %s must be true or false, a number or a string", key.Value)
			continue
		}
		out = append(out, s)
	}
	return out
}
