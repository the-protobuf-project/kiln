package build

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

var fixtures = []struct {
	dir   string
	files []string
}{
	{"library", []string{"acme/library/v1/library.proto"}},
	{"pair", []string{"acme/shop/shop.proto"}},
	{"spans", []string{"spans.proto"}},
	{"syntaxes", []string{"two.proto", "ed.proto"}},
}

func TestGolden(t *testing.T) {
	for _, tc := range fixtures {
		t.Run(tc.dir, func(t *testing.T) {
			m := load(t, tc.dir, tc.files...)
			golden(t, tc.dir+".golden", own(m))

			// The text form holds everything but spans, so parsing it
			// back must give a module that prints the same.
			var c diag.Collector
			printed := text.Print(m)
			again := text.Parse(tc.dir+".kiln", []byte(printed), &c)
			if again == nil {
				t.Fatalf("the printed module does not parse: %v", c.All())
			}
			if text.Print(again) != printed {
				t.Error("print, parse, print is not stable")
			}
		})
	}
}

func TestFileOrder(t *testing.T) {
	files, set := fixture(t, "pair", "acme/shop/shop.proto")
	m := mustBuild(t, files, set)
	var got []string
	for _, f := range m.Files {
		got = append(got, f.Name)
	}
	want := []string{"google/protobuf/descriptor.proto", "acme/shared/options.proto", "acme/shop/shop.proto"}
	if !slices.Equal(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
	if imp := m.Files[2].Imports; len(imp) != 1 || imp[0] != 1 {
		t.Fatalf("imports of shop.proto = %v", imp)
	}
}

// TestFileOrderIsStable checks that the order of the files does not
// depend on the order, or the number of times, they are given in.
func TestFileOrderIsStable(t *testing.T) {
	files, set := fixture(t, "library", "acme/library/v1/library.proto")
	want := text.Print(mustBuild(t, files, set))

	var all []protoreflect.FileDescriptor
	var walk func(fd protoreflect.FileDescriptor)
	walk = func(fd protoreflect.FileDescriptor) {
		all = append(all, fd)
		for i := range fd.Imports().Len() {
			walk(fd.Imports().Get(i).FileDescriptor)
		}
	}
	walk(files[0])
	slices.Reverse(all)
	m := mustBuild(t, all, set)
	if got := text.Print(m); got != want {
		t.Error("the module changes with the order of the input files")
	}
	for id, f := range m.Files {
		for _, imp := range f.Imports {
			if int(imp) >= id {
				t.Errorf("%s (file %d) imports file %d, which comes after it", f.Name, id, imp)
			}
		}
		if id > 0 && f.Name == m.Files[id-1].Name {
			t.Errorf("%s is stored twice", f.Name)
		}
	}
}

func TestShape(t *testing.T) {
	m := load(t, "library", fixtures[0].files...)
	field := func(name string) ir.Field {
		r, _ := lookup(t, m, "acme.library.v1.Book."+name)
		return m.Fields[r.Index]
	}
	if f := field("covers"); f.Card != ir.Map || f.MapKey != ir.Int32 || m.Node(f.Type.Ref).Name != "acme.library.v1.Book.Cover" {
		t.Errorf("covers = %+v", f)
	}
	if _, ok := m.Lookup("acme.library.v1.Book.CoversEntry"); ok {
		t.Error("a map entry message is stored")
	}
	book := m.Messages[field("isbn").Parent]
	if f := field("isbn"); f.Card != ir.Optional || (book.Oneofs[f.Oneof-1].Name != "kind" || book.Oneofs[f.Oneof-1].Synthetic) {
		t.Errorf("isbn = %+v in %+v", f, book.Oneofs)
	}
	if f := field("subtitle"); f.Card != ir.Optional || (book.Oneofs[f.Oneof-1].Name != "_subtitle" || !book.Oneofs[f.Oneof-1].Synthetic) {
		t.Errorf("subtitle = %+v in %+v", f, book.Oneofs)
	}
	if f := field("title"); f.Card != ir.Singular || f.Oneof != 0 || f.Behavior != ir.Required {
		t.Errorf("title = %+v", f)
	}
	if f := field("sequel"); f.Card != ir.Optional {
		t.Errorf("sequel = %+v", f)
	}
	authors := field("authors")
	var got []string
	for _, o := range authors.Options {
		got = append(got, o.Name)
	}
	want := []string{"deprecated", "acme.library.v1.hint", "acme.library.v1.weights", "acme.library.v1.weights"}
	if !slices.Equal(got, want) || len(authors.Options[3].Raw) != 2 {
		t.Errorf("options of authors = %+v", authors.Options)
	}
	r, ok := m.Resource("library.acme.com/Book")
	if res := m.Resources[r.Index]; !ok || m.Node(res.Message).Name != "acme.library.v1.Book" || book.Resource != r {
		t.Errorf("resource = %+v", res)
	}
}
