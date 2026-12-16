package apilinter

import (
	"strings"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/lint"
	"github.com/the-protobuf-project/kiln/compiler/lint/patch"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// context is what turning problems into diagnostics needs.
type context struct {
	pass  *lint.Pass
	files []*patch.File
}

// newContext returns the context for the files of p.
func newContext(p *lint.Pass) *context {
	c := &context{pass: p}
	for _, fd := range p.Files {
		if f := patch.New(fd, p.Module.Sources); f != nil {
			c.files = append(c.files, f)
		}
	}
	return c
}

// file returns the file d is declared in, or nil when its text is unknown.
func (c *context) file(d protoreflect.Descriptor) *patch.File {
	for _, f := range c.files {
		if f.Desc.Path() == d.ParentFile().Path() {
			return f
		}
	}
	return nil
}

// convert returns q as a diagnostic, with a fix when there is one.
func (c *context) convert(q upstream.Problem) diag.Diagnostic {
	// Some messages list details on further lines.
	message, rest, _ := strings.Cut(strings.TrimSpace(q.Message), "\n")
	d := diag.New(string(q.RuleID), diag.Warning, c.span(q), "%s", message)
	if rest = strings.TrimSpace(rest); rest != "" {
		for _, line := range strings.Split(rest, "\n") {
			d = d.WithNote("%s", strings.TrimSpace(line))
		}
	}
	f := c.file(q.Descriptor)
	if f == nil {
		return d
	}
	if s, ok := c.fix(q, f); ok {
		return d.WithSuggestion(s)
	}
	if q.Suggestion != "" {
		return d.WithHelp("use %s", q.Suggestion)
	}
	return d
}

// span returns where q is. The linter often gives a whole declaration, and
// then the name of it is what the reader wants to see.
func (c *context) span(q upstream.Problem) source.Span {
	f := c.file(q.Descriptor)
	if f == nil {
		return source.Span{File: q.Descriptor.ParentFile().Path()}
	}
	if q.Location != nil {
		at := f.Range(q.Location.Span)
		_, isFile := q.Descriptor.(protoreflect.FileDescriptor)
		if at.IsValid() && (isFile || at != f.Decl(q.Descriptor)) {
			return at
		}
	}
	if _, isFile := q.Descriptor.(protoreflect.FileDescriptor); isFile {
		if at := f.Package(); at.IsValid() {
			return at
		}
		return source.Span{File: f.Text.Path, Start: f.Text.Pos(0), End: f.Text.Pos(0)}
	}
	return f.Name(q.Descriptor)
}
