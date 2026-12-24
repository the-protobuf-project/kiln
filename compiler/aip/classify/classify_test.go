package classify

import (
	"os"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// load parses testdata/library.kiln.
func load(t *testing.T) *ir.Module {
	t.Helper()
	data, err := os.ReadFile("testdata/library.kiln")
	if err != nil {
		t.Fatal(err)
	}
	var c diag.Collector
	m := text.Parse("library.kiln", data, &c)
	if m == nil {
		t.Fatalf("fixture does not parse: %v", c.All())
	}
	if ir.Verify(m, &c); len(c.All()) != 0 {
		t.Fatalf("fixture is not well formed: %v", c.All())
	}
	return m
}

// want is what a method of the fixture classifies as. message is the short
// name of the resource message and resource the resource type; "" is none.
type want struct {
	method   string
	class    Class
	verb     string
	message  string
	resource string
}

const (
	bookType  = "lib.example.com/Book"
	shelfType = "lib.example.com/Shelf"
)

// check classifies each method and compares the result.
func check(t *testing.T, m *ir.Module, tests []want) {
	t.Helper()
	for _, tt := range tests {
		r, ok := m.Lookup("lib." + tt.method)
		if !ok {
			t.Errorf("no method %s", tt.method)
			continue
		}
		got := Method(m, r)
		message, resource := "", ""
		if !got.Message.IsZero() {
			message = m.Node(got.Message).Short()
		}
		if !got.Resource.IsZero() {
			resource = m.Node(got.Resource).Name
		}
		if got.Class != tt.class || got.Verb != tt.verb || message != tt.message || resource != tt.resource {
			t.Errorf("%s = %v verb %q message %q resource %q, want %v %q %q %q",
				tt.method, got.Class, got.Verb, message, resource, tt.class, tt.verb, tt.message, tt.resource)
		}
	}
}

func TestStandard(t *testing.T) {
	check(t, load(t), []want{
		{"Library.GetBook", Get, "", "Book", bookType},
		{"Library.GetNote", Get, "", "Note", ""}, // not annotated, but named by the method
		{"Library.ListBooks", List, "", "Book", bookType},
		{"Library.CreateBook", Create, "", "Book", bookType},
		{"Library.CreateShelf", Create, "", "Shelf", shelfType}, // long-running
		{"Library.UpdateBook", Update, "", "Book", bookType},
		{"Library.DeleteBook", Delete, "", "Book", bookType},    // from the reference of name
		{"Library.DeleteShelf", Delete, "", "Shelf", shelfType}, // soft delete returns the resource
		{"Library.DeleteNote", Delete, "", "Note", ""},          // long-running, from the method's noun
		{"Library.UndeleteShelf", Undelete, "", "Shelf", shelfType},
		{"Library.BatchGetBooks", BatchGet, "", "Book", bookType},
		{"Library.BatchCreateBooks", BatchCreate, "", "Book", bookType},
		{"Library.BatchUpdateBooks", BatchUpdate, "", "Book", bookType}, // long-running
		{"Library.BatchDeleteBooks", BatchDelete, "", "Book", bookType},
		{"Library.BatchDeleteNotes", BatchDelete, "", "Note", ""}, // lists Delete requests
	})
}

func TestNearMiss(t *testing.T) {
	check(t, load(t), []want{
		{"Library.GetShelf", Custom, "get", "Shelf", shelfType},              // returns GetShelfResponse; the path binds name to a Shelf
		{"Library.GetIamPolicy", Custom, "getIamPolicy", "Shelf", shelfType}, // the path binds resource to a Shelf
		{"Library.GetPage", Custom, "get", "", ""},                           // no name field
		{"Library.ListShelves", Custom, "list", "", ""},                      // no page_token
		{"Library.CreateNote", Custom, "create", "", ""},                     // the request holds no Note
		{"Library.UpdateShelf", Custom, "update", "", ""},                    // update_mask is a string
		{"Library.DeletePage", Custom, "delete", "", ""},                     // returns DeletePageResponse
		{"Library.UndeleteBook", Custom, "undelete", "Book", bookType},       // returns Empty
		{"Library.BatchGetShelves", Custom, "batchGet", "", ""},              // lists no names
		{"Library.BatchCreateShelves", Custom, "batch", "", ""},              // response has no repeated field
		{"Library.BatchUpdateShelves", Custom, "batch", "", ""},              // lists no Update requests
		{"Library.BatchDeleteShelves", Custom, "batchDelete", "", ""},        // served with DELETE
		{"Odd.GetBook", Custom, "get", "Book", bookType},                     // streams its response
		{"Odd.ListBooks", Custom, "list", "Book", bookType},                  // served with POST; the child_type of parent names the Book
		{"Odd.DeleteBook", Custom, "delete", "Book", bookType},               // request is GetBookRequest
		{"Odd.CreateShelf", Custom, "create", "", ""},                        // Operation with no operation_info
		{"Odd.Getaway", Custom, "getaway", "Book", bookType},                 // "Get" is not a word of the name
	})
}

func TestCustom(t *testing.T) {
	m := load(t)
	check(t, m, []want{
		{"Library.ArchiveBook", Custom, "archive", "Book", bookType},
		{"Library.PurgeBook", Custom, "purge", "Book", bookType}, // no reference: the path binds name to a pattern of Book
		{"Library.PurgeNote", Custom, "purge", "", ""},           // no resource has the pattern notes/*
		{"Library.SearchBooks", Custom, "search", "", ""},
		{"Library.TranslateText", Custom, "translate", "", ""},
	})
	book, _ := m.Lookup("lib.Book")
	for _, r := range []ir.Ref{{}, book, {Kind: ir.KindMethod, Index: 9999}} {
		if got := Method(m, r); got != (Result{}) {
			t.Errorf("Method(%v) = %+v, want the zero Result", r, got)
		}
	}
}

func TestClass(t *testing.T) {
	aips := map[Class]int{Get: 131, List: 132, Create: 133, Update: 134, Delete: 135, Custom: 136,
		Undelete: 164, BatchGet: 231, BatchCreate: 233, BatchUpdate: 234, BatchDelete: 235}
	for c, n := range aips {
		if c.AIP() != n || c.Standard() != (c != Custom) || c.String() == "unknown" {
			t.Errorf("%v: AIP %d, Standard %v", c, c.AIP(), c.Standard())
		}
	}
	if Unknown.Standard() || Unknown.AIP() != 0 || Class(200).String() != "unknown" || BatchGet.String() != "batch_get" {
		t.Error("Unknown or an out-of-range Class is not handled")
	}
	for name, verb := range map[string]string{"ArchiveBook": "archive", "XMLParse": "xml", "Archive": "archive", "AB": "ab", "A": "a", "": ""} {
		if got := NameVerb(name); got != verb {
			t.Errorf("NameVerb(%q) = %q, want %q", name, got, verb)
		}
	}
}
