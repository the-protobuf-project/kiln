package apilinter

import (
	"strings"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/lint/patch"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// wellKnown maps the types the linter suggests to the files that hold them.
var wellKnown = map[string]string{
	"google.protobuf.Timestamp":    "google/protobuf/timestamp.proto",
	"google.protobuf.Duration":     "google/protobuf/duration.proto",
	"google.protobuf.Empty":        "google/protobuf/empty.proto",
	"google.protobuf.FieldMask":    "google/protobuf/field_mask.proto",
	"google.protobuf.Struct":       "google/protobuf/struct.proto",
	"google.longrunning.Operation": "google/longrunning/operations.proto",
}

// suggested turns the replacement text the linter gives into edits. What it
// replaces depends on where the problem is: the name of a declaration, a
// type, or an option. It returns no edits when the place is none of these,
// because the text then does not stand for what is written there.
func (c *context) suggested(q upstream.Problem, f *patch.File) diag.Suggestion {
	at, d, text := source.Span{}, q.Descriptor, q.Suggestion
	if q.Location != nil {
		at = f.Range(q.Location.Span)
	}
	written := f.Text.Text(at)
	statement := func(s string) bool { return strings.HasPrefix(s, "option ") || strings.HasPrefix(s, "syntax") }
	switch m, isMethod := d.(protoreflect.MethodDescriptor); {
	case statement(text) && statement(written):
		return replace(at, text)
	case statement(text) && isMethod && !at.IsValid():
		return diag.Suggestion{Message: "add the option", Applicability: diag.MaybeIncorrect, Edits: f.MethodOption(m, text)}
	case !at.IsValid() || statement(text) || written == text:
		return diag.Suggestion{}
	case at == f.Name(d):
		return c.rename(d, text)
	case isType(q.Location.Path, d):
		return retype(f, d, at, text)
	}
	return diag.Suggestion{}
}

// isType reports whether path ends at the type of the field or method d.
func isType(path []int32, d protoreflect.Descriptor) bool {
	if len(path) == 0 {
		return false
	}
	last := path[len(path)-1]
	switch d.(type) {
	case protoreflect.FieldDescriptor:
		return last == 5 || last == 6
	case protoreflect.MethodDescriptor:
		return last == 2 || last == 3
	}
	return false
}

// retype replaces the type written at span with text, and imports the file
// of a type that is well known.
func retype(f *patch.File, d protoreflect.Descriptor, span source.Span, text string) diag.Suggestion {
	// The span is the type alone, so a label stays unless text has one.
	if _, ok := d.(protoreflect.FieldDescriptor); ok && strings.HasPrefix(text, "repeated ") {
		if label := f.Path(f.PathOf(d, 4)); label.IsValid() {
			span.Start = label.Start
		}
	}
	if f.Text.Text(span) == text {
		return diag.Suggestion{}
	}
	s := replace(span, text)
	if path := wellKnown[text]; path != "" {
		s.Edits = append(s.Edits, f.Import(path)...)
	}
	return s
}

// rename gives d another name. A field that an HTTP rule or a signature
// names needs more than that, which a person has to do.
func (c *context) rename(d protoreflect.Descriptor, to string) diag.Suggestion {
	s := diag.Suggestion{Message: "rename it to " + to, Applicability: diag.MaybeIncorrect, Edits: patch.Rename(c.files, d, to)}
	if fd, ok := d.(protoreflect.FieldDescriptor); ok && c.inText(fd) {
		s.Message += ", here and in the options that name it"
		s.Applicability = diag.HasPlaceholders
	}
	return s
}

// inText reports whether a method that takes the message of fd names fd in
// its HTTP rule or its signatures.
func (c *context) inText(fd protoreflect.FieldDescriptor) bool {
	m, name := c.pass.Module, string(fd.Name())
	in, ok := m.Lookup(string(fd.ContainingMessage().FullName()))
	if !ok {
		return true
	}
	for _, x := range m.Methods {
		if x.Input != in {
			continue
		}
		for _, h := range x.HTTP {
			if h.Body == name || strings.Contains(h.Path, "{"+name) {
				return true
			}
		}
		for _, sig := range x.Signatures {
			for _, field := range sig {
				if field == name || strings.HasPrefix(field, name+".") {
					return true
				}
			}
		}
	}
	return false
}
