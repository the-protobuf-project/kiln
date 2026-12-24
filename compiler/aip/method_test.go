package aip

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/aip/classify"
	"github.com/the-protobuf-project/kiln/compiler/fact"
)

func TestMethodKeys(t *testing.T) {
	const ro, idem, destr = 1, 2, 4
	tests := []struct {
		method   string
		class    classify.Class
		flags    int
		verb     string
		resource string
	}{
		{"GetBook", classify.Get, ro | idem, "", "Book"},
		{"GetShelf", classify.Get, ro | idem, "", "Shelf"}, // no HTTP rule
		{"ListBooks", classify.List, ro | idem, "", "Book"},
		{"CreateBook", classify.Create, 0, "", "Book"},
		{"UpdateBook", classify.Update, 0, "", "Book"},      // PATCH
		{"UpdateShelf", classify.Update, idem, "", "Shelf"}, // PUT
		{"DeleteBook", classify.Delete, idem | destr, "", "Book"},
		{"DeleteShelf", classify.Delete, idem | destr, "", "Shelf"}, // no HTTP rule
		{"UndeleteBook", classify.Undelete, 0, "undelete", "Book"},
		{"BatchGetBooks", classify.BatchGet, ro | idem, "batchGet", "Book"},
		{"BatchDeleteBooks", classify.BatchDelete, destr, "batchDelete", "Book"}, // POST
		{"ArchiveBook", classify.Custom, 0, "archive", "Book"},                   // verb from the name
		{"ExpungeBook", classify.Custom, destr, "expunge", "Book"},
		{"SearchBooks", classify.Custom, ro | idem, "search", ""},  // POST, read-only by its verb
		{"CountBooks", classify.Custom, ro | idem, "count", ""},    // GET
		{"ProbeBook", classify.Custom, ro | idem, "probe", "Book"}, // HEAD, safe as GET is
		{"PeekBook", classify.Custom, ro | idem, "peek", "Book"},   // NO_SIDE_EFFECTS, no HTTP rule
		{"TouchBook", classify.Custom, idem, "touch", "Book"},      // IDEMPOTENT, POST
	}
	f := load(t, 0)
	for _, tt := range tests {
		r := f.ref("Library." + tt.method)
		if v := fact.Get(f.q, MethodClass, r); v.V != tt.class || v.Source != fact.Derived || v.Rule != "aip/class-from-shape" {
			t.Errorf("%s: method_class = %+v, want %v", tt.method, v, tt.class)
		}
		got := 0
		for i, k := range []*fact.Key[bool]{ReadOnly, Idempotent, Destructive} {
			v := fact.Get(f.q, k, r)
			if v.Source != fact.Derived {
				t.Errorf("%s: %s is not derived: %+v", tt.method, k.ID, v)
			}
			if v.V {
				got |= 1 << i
			}
		}
		if got != tt.flags {
			t.Errorf("%s: read_only|idempotent|destructive = %03b, want %03b", tt.method, got, tt.flags)
		}
		if v := fact.Get(f.q, CustomVerb, r); v.V != tt.verb || v.Source != fact.Derived {
			t.Errorf("%s: custom_verb = %+v, want %q", tt.method, v, tt.verb)
		}
		if v := fact.Get(f.q, Resource, r); v.V != f.resource(tt.resource) || v.Ok() != true || (v.Source == fact.Derived) != (tt.resource != "") {
			t.Errorf("%s: resource = %+v, want %s", tt.method, v, tt.resource)
		}
	}
	f.clean()
}

func TestCatalogue(t *testing.T) {
	f := load(t, 0)
	ids := f.table.Keys()
	if len(ids) != len(Keys()) || len(ids) != 25 {
		t.Fatalf("%d keys registered from %d, want 25: %v", len(ids), len(Keys()), ids)
	}
	get := f.ref("Library.GetBook")
	for _, id := range ids {
		if id[:4] != "aip." {
			t.Errorf("key %q is not owned by aip", id)
		}
		if _, ok := f.table.Explain(id, get); !ok {
			t.Errorf("Explain does not know %s", id)
		}
	}
	// Asking a key about the wrong kind of node is the one thing reported.
	if n := len(f.diags.All()); n == 0 {
		t.Error("no key objected to being asked about a method")
	}

	f = load(t, 0)
	info, _ := f.table.Explain("aip.idempotent", get)
	want := []fact.Read{{ID: "aip.method_class", Ref: get}, {ID: "aip.read_only", Ref: get}}
	if info.Value != true || info.Rule != "aip/idempotent-from-verb" || len(info.Reads) != 2 || info.Reads[0] != want[0] || info.Reads[1] != want[1] {
		t.Errorf("Explain(aip.idempotent) = %+v", info)
	}
	info, _ = f.table.Explain("aip.method_class", get)
	if len(info.Reads) != 1 || info.Reads[0].ID != "aip.classification" {
		t.Errorf("method_class reads %v, want aip.classification", info.Reads)
	}
	f.clean()
}

func TestEditionAndOverlay(t *testing.T) {
	// Before edition 2026 no rule applies, so every key gives its default.
	f := load(t, 2025)
	get := f.ref("Library.GetBook")
	if v := fact.Get(f.q, ReadOnly, get); v.V || v.Source != fact.Default {
		t.Errorf("edition 2025: read_only = %+v", v)
	}
	f = load(t, Edition)
	if v := fact.Get(f.q, ReadOnly, get); !v.V || v.Rule != "aip/read-only-from-class" {
		t.Errorf("edition 2026: read_only = %+v", v)
	}
	// The keys read each other through the table, so an overlay on the
	// class changes what follows from it.
	archive := f.ref("Library.ArchiveBook")
	f.table.Override("aip.method_class", archive, classify.Delete, f.m.Node(archive).Span)
	if v := fact.Get(f.q, Destructive, archive); !v.V {
		t.Errorf("destructive after the class was overridden = %+v", v)
	}
	if v := fact.Get(f.q, CustomVerb, archive); v.V != "" {
		t.Errorf("custom_verb after the class was overridden = %+v", v)
	}
	f.clean()
}
