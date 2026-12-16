// Package rules holds the lint rules that are kiln's own: the ones that need
// facts, which Google's API linter does not have.
package rules

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/lint"
	"github.com/the-protobuf-project/kiln/compiler/lint/patch"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The codes of the rules.
const (
	// CodeRedundantAnnotation is an option that says what kiln derives.
	CodeRedundantAnnotation = "kiln::redundant-annotation"
	// CodeRedundantOverlay is a line of kiln.yaml that says what kiln
	// derives or an option already says.
	CodeRedundantOverlay = "kiln::redundant-overlay"
	// CodeSensitiveName is a field that is named like a secret and is not
	// marked as one.
	CodeSensitiveName = "kiln::sensitive-name"
)

// Rules returns kiln's own rules.
func Rules() []lint.Rule {
	return []lint.Rule{
		{Code: CodeRedundantAnnotation, About: "an option should not repeat what kiln derives", Default: lint.Warn, Check: annotation},
		{Code: CodeRedundantOverlay, About: "kiln.yaml should not repeat what kiln knows without it", Default: lint.Warn, Check: overlay},
		{Code: CodeSensitiveName, About: "a field named like a secret should be marked debug_redact", Default: lint.Warn, Check: sensitive},
	}
}

// root reports whether p was asked to check file.
func root(p *lint.Pass, file ir.FileID) bool {
	for _, r := range p.Roots {
		if r == file {
			return true
		}
	}
	return false
}

// fileOf returns the descriptor and text of the file called path, or nil.
func fileOf(p *lint.Pass, path string) *patch.File {
	for _, fd := range p.Files {
		if fd.Path() == path {
			return patch.New(fd, p.Module.Sources)
		}
	}
	return nil
}

// annotation checks CodeRedundantAnnotation.
func annotation(p *lint.Pass) {
	for _, info := range p.Facts.Redundant() {
		n := p.Module.Node(info.Ref)
		if !root(p, n.File) {
			continue
		}
		derived := p.Facts.Format(info.Value)
		d := diag.New(CodeRedundantAnnotation, diag.Warning, info.Span, "this option repeats what kiln derives").
			WithNote("%s of %s is %s without it", info.ID, n.Short(), derived)
		if n.NameSpan.IsValid() {
			d = d.WithLabel(n.NameSpan, "kiln answers this from the shape of the API")
		}
		if f := fileOf(p, info.Span.File); f != nil {
			if edits := f.Delete(info.Span); len(edits) > 0 {
				d = d.WithSuggestion(diag.Suggestion{Message: "delete it", Edits: edits, Applicability: diag.MachineApplicable})
			}
		}
		p.Report(d)
	}
}

// overlay checks CodeRedundantOverlay.
func overlay(p *lint.Pass) {
	for _, o := range p.Facts.Overrides() {
		if !o.Idle {
			continue
		}
		d := diag.New(CodeRedundantOverlay, diag.Warning, o.Span, "this setting of %s changes nothing", o.ID).
			WithNote("every node it applies to has this value without it")
		if f := p.Module.Sources.Get(o.Span.File); f != nil && oneOfMany(f, o.Span.Start.Line, o.ID) {
			n := o.Span.Start.Line
			line := source.Span{File: f.Path, Start: f.At(n, 1), End: f.At(n, len(f.Line(n))+1)}
			d = d.WithSuggestion(diag.Suggestion{Message: "delete the line", Applicability: diag.MachineApplicable,
				Edits: []diag.Edit{{Span: f.Whole(line)}}})
		} else {
			d = d.WithHelp("delete the rule")
		}
		p.Report(d)
	}
}

// oneOfMany reports whether line n of a YAML file holds only the setting key
// and a neighbour holds another one, so that the line can go on its own.
func oneOfMany(f *source.File, n int, key string) bool {
	indent := f.Indent(n)
	if !strings.HasPrefix(f.Line(n), indent+key+":") {
		return false
	}
	for _, other := range []int{n - 1, n + 1} {
		if line := f.Line(other); len(line) > len(indent) && f.Indent(other) == indent && line[len(indent)] != '#' {
			return true
		}
	}
	return false
}

// descriptor finds the field called name in fd.
func descriptor(fd protoreflect.FileDescriptor, name string) protoreflect.FieldDescriptor {
	rest, ok := strings.CutPrefix(name, string(fd.Package())+".")
	if fd.Package() == "" {
		rest, ok = name, true
	}
	if !ok {
		return nil
	}
	parts := strings.Split(rest, ".")
	messages := fd.Messages()
	for i, part := range parts {
		if i == len(parts)-1 {
			return nil
		}
		m := messages.ByName(protoreflect.Name(part))
		if m == nil {
			return nil
		}
		if i == len(parts)-2 {
			return m.Fields().ByName(protoreflect.Name(parts[i+1]))
		}
		messages = m.Messages()
	}
	return nil
}
