package aip

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

func TestMessageKeys(t *testing.T) {
	tests := []struct {
		message string
		stored  bool
		key     string // the short name of the primary key field, "" for none
		times   Times
	}{
		{"Shelf", true, "name", CreateTime},
		{"Book", true, "id", CreateTime | UpdateTime | DeleteTime}, // IDENTIFIER wins; expire_time is a string
		{"Publisher", true, "", 0},                                 // no name field
		{"Page", true, "name", 0},                                  // delete_time is repeated
		{"Box", true, "", 0},                                       // name is not a string
		{"GetBookRequest", false, "", 0},                           // has a name, is not a resource
	}
	f := load(t, 0)
	for _, tt := range tests {
		r := f.ref(tt.message)
		if v := fact.Get(f.q, Stored, r); v.V != tt.stored || v.Source != fact.Derived {
			t.Errorf("%s: stored = %+v", tt.message, v)
		}
		want := ir.Ref{}
		if tt.key != "" {
			want = f.ref(tt.message + "." + tt.key)
		}
		if v := fact.Get(f.q, PrimaryKey, r); v.V != want {
			t.Errorf("%s: primary_key = %+v, want %s", tt.message, v, tt.key)
		}
		if v := fact.Get(f.q, Timestamps, r); v.V != tt.times || v.Source != fact.Derived {
			t.Errorf("%s: timestamps = %v, want %v", tt.message, v.V, tt.times)
		}
		if v := fact.Get(f.q, SoftDelete, r); v.V != tt.times.Has(DeleteTime) || v.Source != fact.Derived {
			t.Errorf("%s: soft_delete = %+v", tt.message, v)
		}
	}
	if got := (CreateTime | DeleteTime).String(); got != "create_time,delete_time" || Times(0).String() != "" {
		t.Errorf("Times.String = %q", got)
	}
	f.clean()
}

// TestPrimaryKeyNameField checks that the field that name_field names is the
// primary key, before one marked IDENTIFIER, and that a name_field that
// names no field of the message changes nothing.
func TestPrimaryKeyNameField(t *testing.T) {
	f := load(t, 0)
	f.m.Resources[f.resource("Book").Index].NameField = "isbn"
	f.m.Resources[f.resource("Shelf").Index].NameField = "missing"
	for msg, key := range map[string]string{"Book": "isbn", "Shelf": "name"} {
		if v := fact.Get(f.q, PrimaryKey, f.ref(msg)); v.V != f.ref(msg+"."+key) {
			t.Errorf("%s: primary_key = %+v, want %s", msg, v, key)
		}
	}
	f.clean()
}

func TestFieldKeys(t *testing.T) {
	tests := []struct {
		field                       string
		required, output, immutable bool
		references                  string
	}{
		{"Book.isbn", true, false, true, ""},
		{"Book.create_time", false, true, false, ""},
		{"Book.shelf", false, false, false, "Shelf"},
		{"GetBookRequest.name", true, false, false, "Book"},
		{"ListBooksRequest.parent", true, false, false, "Shelf"}, // child_type Book: its parent
		{"SearchBooksRequest.query", false, false, false, ""},
		{"SearchBooksRequest.anything", false, false, false, ""}, // type "*"
		{"SearchBooksRequest.missing", false, false, false, ""},  // not in the module
		{"SearchBooksRequest.orphan", false, false, false, ""},   // child_type of a top-level resource
	}
	f := load(t, 0)
	for _, tt := range tests {
		r := f.ref(tt.field)
		for i, k := range []*fact.Key[bool]{Required, OutputOnly, Immutable} {
			if v := fact.Get(f.q, k, r); v.V != []bool{tt.required, tt.output, tt.immutable}[i] || v.Source != fact.Derived {
				t.Errorf("%s: %s = %+v", tt.field, k.ID, v)
			}
		}
		if v := fact.Get(f.q, References, r); v.V != f.resource(tt.references) {
			t.Errorf("%s: references = %+v, want %s", tt.field, v, tt.references)
		}
	}
	f.clean()
}

func TestParent(t *testing.T) {
	f := load(t, 0)
	for child, parent := range map[string]string{
		"Shelf": "", "Publisher": "", "User": "", // top level
		"Book":     "Shelf", // two patterns: the first one decides
		"Page":     "Book",  // nested twice
		"Settings": "User",  // a singleton, under a resource with no message
		"Box":      "",      // one bad pattern, and a parent that is not in the module
	} {
		if v := fact.Get(f.q, Parent, f.resource(child)); v.V != f.resource(parent) || v.Source != fact.Derived || v.Rule != "aip/parent-from-pattern" {
			t.Errorf("parent of %s = %+v, want %q", child, v, parent)
		}
	}
	f.clean()
}

func TestDescription(t *testing.T) {
	f := load(t, 0)
	tests := []struct{ node, summary string }{
		{"Library.GetBook", "Retrieves one book."},
		{"Book", "A book."},
		{"Shelf", "A shelf"},
		{"Publisher", ""},
	}
	for _, tt := range tests {
		r := f.ref(tt.node)
		d, s := fact.Get(f.q, Description, r), fact.Get(f.q, Summary, r)
		if d.V != f.m.Node(r).Comment || s.V != tt.summary || (d.Source == fact.Derived) != (tt.summary != "") {
			t.Errorf("%s: description %+v, summary %+v", tt.node, d, s)
		}
	}
	for in, want := range map[string]string{
		"Retrieves, e.g. by name, a\nbook. Then more.": "Retrieves, e.g. by name, a book.",
		"Is v1.2 ready? Yes.":                          "Is v1.2 ready?",
		"No stop\n\nSecond paragraph.":                 "No stop",
		"  ":                                           "",
	} {
		if got := firstSentence(in); got != want {
			t.Errorf("firstSentence(%q) = %q, want %q", in, got, want)
		}
	}
	if v := fact.Get(f.q, ErrorDomain, f.ref("Library")); v.V != "library.example.com" || v.Rule != "aip/error-domain-from-host" {
		t.Errorf("error_domain = %+v", v)
	}
	if v := fact.Get(f.q, ErrorDomain, f.ref("Bare")); v.V != "" || v.Source != fact.Default {
		t.Errorf("error_domain of a service with no host = %+v", v)
	}
	f.clean()
}
