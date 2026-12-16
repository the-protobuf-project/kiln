package apilinter

import (
	"regexp"
	"strings"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/lint/patch"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// fixer makes the fix of one rule. It returns no edits when the problem is
// not one it can fix.
type fixer func(c *context, q upstream.Problem, f *patch.File) diag.Suggestion

// fixes holds the rules whose fix the linter does not give itself. A fix is
// MachineApplicable only when nothing that is generated changes its name;
// the Java options are not, because they name the Java classes.
var fixes = map[string]fixer{
	"core::0191::java-multiple-files": func(_ *context, _ upstream.Problem, f *patch.File) diag.Suggestion {
		if strings.Contains(string(f.Text.Content), "java_multiple_files") {
			return diag.Suggestion{} // it is set to false
		}
		return one("add the option", diag.MaybeIncorrect, f.FileOption("option java_multiple_files = true;"))
	},
	"core::0191::java-outer-classname": func(_ *context, q upstream.Problem, f *patch.File) diag.Suggestion {
		name := quoted(q.Message)
		if name == "" || strings.Contains(string(f.Text.Content), "java_outer_classname") {
			return diag.Suggestion{}
		}
		return one("add the option", diag.MaybeIncorrect, f.FileOption("option java_outer_classname = \""+name+"\";"))
	},
	"core::0191::java-package": func(_ *context, q upstream.Problem, f *patch.File) diag.Suggestion {
		if q.Suggestion != "" {
			return diag.Suggestion{} // it is set; the linter says to what
		}
		stmt := "option java_package = \"com." + string(f.Desc.Package()) + "\";"
		return one("add the option", diag.MaybeIncorrect, f.FileOption(stmt))
	},
	"core::0123::resource-singular": func(c *context, q upstream.Problem, f *patch.File) diag.Suggestion {
		name := quoted(q.Message)
		at := c.span(q)
		if name == "" || strings.Contains(f.Text.Text(at), "singular") {
			return diag.Suggestion{}
		}
		return diag.Suggestion{Message: "declare it", Applicability: diag.MachineApplicable,
			Edits: f.Inside(at, "singular: \""+name+"\"")}
	},
	"core::0123::resource-plural": func(c *context, q upstream.Problem, f *patch.File) diag.Suggestion {
		name := c.collection(q.Descriptor)
		at := c.span(q)
		if name == "" || strings.Contains(f.Text.Text(at), "plural") {
			return diag.Suggestion{}
		}
		return diag.Suggestion{Message: "declare it, from the pattern", Applicability: diag.MaybeIncorrect,
			Edits: f.Inside(at, "plural: \""+name+"\"")}
	},
}

// one returns a suggestion of a single edit.
func one(message string, a diag.Applicability, e diag.Edit) diag.Suggestion {
	return diag.Suggestion{Message: message, Applicability: a, Edits: []diag.Edit{e}}
}

// missing finds the annotation that a message asks for, as in "should
// include `(google.api.field_behavior) = REQUIRED`".
var missing = regexp.MustCompile("include `(\\(google\\.api\\.(field_behavior|method_signature)\\) = [^`]+)`")

// fix returns the fix of q: the one in fixes, or one made from what the
// linter says.
func (c *context) fix(q upstream.Problem, f *patch.File) (diag.Suggestion, bool) {
	s := diag.Suggestion{Applicability: diag.MaybeIncorrect}
	if make := fixes[string(q.RuleID)]; make != nil {
		s = make(c, q, f)
	}
	if len(s.Edits) == 0 {
		if m := missing.FindStringSubmatch(q.Message); m != nil {
			s = c.annotate(q, f, m[1], m[2])
		} else if q.Suggestion != "" {
			s = c.suggested(q, f)
		}
	}
	return s, len(s.Edits) > 0
}

// annotate adds option to the field or the method of q.
func (c *context) annotate(q upstream.Problem, f *patch.File, option, kind string) diag.Suggestion {
	s := diag.Suggestion{Message: "add the annotation", Applicability: diag.MaybeIncorrect}
	needs := "google/api/client.proto"
	switch d := q.Descriptor.(type) {
	case protoreflect.FieldDescriptor:
		s.Edits = f.FieldOption(d, option)
	case protoreflect.MethodDescriptor:
		s.Edits = f.MethodOption(d, "option "+option+";")
	}
	if kind == "field_behavior" {
		needs = "google/api/field_behavior.proto"
	}
	if len(s.Edits) > 0 {
		s.Edits = append(s.Edits, f.Import(needs)...)
	}
	return s
}

// collection returns the collection a resource's first pattern ends in:
// "books" for "shelves/{shelf}/books/{book}".
func (c *context) collection(d protoreflect.Descriptor) string {
	r, ok := c.pass.Module.Lookup(string(d.FullName()))
	if !ok {
		return ""
	}
	res := c.pass.Module.Messages[r.Index].Resource
	if res.IsZero() || len(c.pass.Module.Resources[res.Index].Patterns) == 0 {
		return ""
	}
	parts := strings.Split(c.pass.Module.Resources[res.Index].Patterns[0], "/")
	if n := len(parts); n >= 2 && strings.HasPrefix(parts[n-1], "{") && !strings.HasPrefix(parts[n-2], "{") {
		return parts[n-2]
	}
	return ""
}

// quoted returns the last text in double quotes in message, or "".
func quoted(message string) string {
	parts := strings.Split(message, "\"")
	if len(parts) < 3 {
		return ""
	}
	return parts[len(parts)-2]
}

// replace returns a suggestion that puts text at span.
func replace(span source.Span, text string) diag.Suggestion {
	return diag.Replace("use "+text, span, text, diag.MaybeIncorrect)
}
