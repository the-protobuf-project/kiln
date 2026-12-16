package build

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// TestNameSpans checks, for every node of every fixture that has source,
// that the name span covers exactly the name and the span holds it.
func TestNameSpans(t *testing.T) {
	for _, tc := range fixtures {
		m := load(t, tc.dir, tc.files...)
		checked := 0
		for _, k := range ir.Kinds() {
			if k == ir.KindFile || k == ir.KindResource {
				continue // these are not named by an identifier
			}
			for i := range m.Count(k) {
				n := m.Node(ir.Ref{Kind: k, Index: uint32(i)})
				f := m.Sources.Get(m.Files[n.File].Name)
				if f == nil {
					if n.Span.IsValid() || n.NameSpan.IsValid() {
						t.Errorf("%s has a span but no source", n.Name)
					}
					continue
				}
				checked++
				got := f.Text(n.NameSpan)
				// The field or extension of a group has the name of the group in lower case.
				if got != n.Short() && strings.ToLower(got) != n.Short() {
					t.Errorf("name span of %s %s covers %q", k, n.Name, got)
				}
				if !n.Span.Contains(n.NameSpan) || !strings.Contains(f.Text(n.Span), got) {
					t.Errorf("span of %s %s is %q", k, n.Name, f.Text(n.Span))
				}
			}
		}
		if checked == 0 {
			t.Errorf("%s: no node has source", tc.dir)
		}
	}
}

func TestSpansWithTabsAndUnicode(t *testing.T) {
	m := load(t, "spans", "spans.proto")
	f := m.Sources.Get("spans.proto")
	cases := []struct {
		name string
		// line and col are where the name starts, counted in bytes.
		line, col int
		decl      string
	}{
		{"spans.Plain", 6, 33, ""},
		{"spans.Plain.tabbed", 7, 9, "string tabbed = 1;"},
		{"spans.Plain.both", 8, 18, `string both = 2 [json_name = "bœth", deprecated = true];`},
		{"spans.Plain.kind", 9, 24, "Kind kind = 3;"},
		{"spans.Plain.Inner", 10, 10, "message\tInner\t{\n\t\t/* é */ int32\tdeep = 1;\n\t}"},
		{"spans.Plain.Inner.deep", 11, 18, "int32\tdeep = 1;"},
		{"spans.Kind", 15, 15, ""},
		{"spans.KIND_FREE", 17, 22, "KIND_FREE = 1 [deprecated = true];"},
		{"spans.Echo", 20, 19, ""},
		{"spans.Echo.Say", 21, 15, "rpc Say(Plain) returns (Plain) { option deprecated = true; }"},
	}
	for _, tc := range cases {
		_, n := lookup(t, m, tc.name)
		start := n.NameSpan.Start
		if start.Line != tc.line || start.Col != tc.col || f.At(tc.line, tc.col).Offset != start.Offset {
			t.Errorf("%s: name starts at %+v, want line %d col %d", tc.name, start, tc.line, tc.col)
		}
		if got := f.Text(n.NameSpan); got != n.Short() {
			t.Errorf("%s: name span covers %q", tc.name, got)
		}
		if got := f.Text(n.Span); tc.decl != "" && got != tc.decl {
			t.Errorf("%s: span covers %q", tc.name, got)
		}
	}
	if whole := f.Text(m.Files[len(m.Files)-1].Span); !strings.HasPrefix(whole, "syntax") || !strings.HasSuffix(whole, "}") {
		t.Errorf("the file span covers %q", whole)
	}
	for name, want := range map[string]string{
		"spans.Plain.both": "deprecated = true",
		"spans.KIND_FREE":  "deprecated = true",
		"spans.Echo.Say":   "option deprecated = true;",
	} {
		_, n := lookup(t, m, name)
		if len(n.Options) != 1 || f.Text(n.Options[0].Span) != want {
			t.Errorf("%s: option spans cover %q", name, f.Text(n.Options[0].Span))
		}
	}
}

func TestOptionAndResourceSpans(t *testing.T) {
	m := load(t, "library", "acme/library/v1/library.proto")
	f := m.Sources.Get("acme/library/v1/library.proto")
	text := func(s source.Span) string { return strings.Join(strings.Fields(f.Text(s)), " ") }

	_, book := lookup(t, m, "acme.library.v1.Book")
	want := []string{"option deprecated = true;", `option (audit).owner = "librarians"; option (audit).strict = true;`}
	for i, o := range book.Options {
		if text(o.Span) != want[i] {
			t.Errorf("option %s of Book covers %q", o.Name, text(o.Span))
		}
	}
	_, authors := lookup(t, m, "acme.library.v1.Book.authors")
	want = []string{"deprecated = true", `(hint) = "sorted"`, "(weights) = 3", "(weights) = 500"}
	for i, o := range authors.Options {
		if text(o.Span) != want[i] {
			t.Errorf("option %s of authors covers %q", o.Name, text(o.Span))
		}
	}
	for typ, want := range map[string]string{
		"library.acme.com/Book":   `option (google.api.resource) = { type: "library.acme.com/Book" pattern: "shelves/{shelf}/books/{book}" singular: "book" plural: "books" };`,
		"library.acme.com/Shelf":  `option (google.api.resource_definition) = { type: "library.acme.com/Shelf" pattern: "shelves/{shelf}" };`,
		"library.acme.com/Author": `option (google.api.resource_definition) = { type: "library.acme.com/Author" pattern: "authors/{author}" pattern: "shelves/{shelf}/authors/{author}" singular: "author" };`,
	} {
		r, ok := m.Resource(typ)
		if !ok || text(m.Node(r).Span) != want {
			t.Errorf("resource %s covers %q", typ, text(m.Node(r).Span))
		}
	}
	if _, name := lookup(t, m, "google.api.Http"); name.Span.IsValid() || name.NameSpan.IsValid() {
		t.Error("a node of a file without source has a span")
	}
}
