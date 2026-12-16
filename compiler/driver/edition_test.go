package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// TestEdition2024 checks what edition 2024 adds to the graph, and that its
// text form keeps it.
func TestEdition2024(t *testing.T) {
	var c diag.Collector
	res, err := Load(context.Background(), Options{Inputs: []string{"../frontend/proto/testdata/modern"}, ImportPaths: []string{"../frontend/proto/testdata/modern"}}, &c)
	if err != nil {
		t.Fatalf("%v: %v", err, c.All())
	}
	printed := text.Print(res.Module)
	for _, want := range []string{
		"\n  edition 2024\n",
		"\n  import acme/v1/options.proto option\n",
		"\n  message acme.v1.Shelf\n",
		"\n    message acme.v1.Shelf.Inner local\n",
		"\n    message acme.v1.Shelf.Shared\n",
		"\n  enum acme.v1.Color closed\n",
		"\n  enum acme.v1.Hidden local\n",
	} {
		if !strings.Contains(printed, want) {
			t.Errorf("no %q in\n%s", want, text.PrintFiles(res.Module, res.Roots))
		}
	}
	again := text.Parse("modern.kiln", []byte(printed), &c)
	if again == nil || text.Print(again) != printed {
		t.Errorf("print, parse, print is not stable: %v", c.All())
	}
}

// TestAgainstEdition2024 checks a move to edition 2024, where what is nested
// in a message becomes local.
func TestAgainstEdition2024(t *testing.T) {
	modern := strings.Replace(edition, "2023", "2024", 1)
	codes, messages := against(t, edition, modern)
	if len(codes) != 1 || codes[0] != "error local" || !strings.HasPrefix(messages[0], "Extra is now local") {
		t.Errorf("a nested message: %v %q", codes, messages)
	}
	exported := strings.Replace(modern, "  message Extra", "  export message Extra", 1)
	if codes, messages := against(t, edition, exported); len(codes) != 0 {
		t.Errorf("an exported message: %v %q", codes, messages)
	}
	hidden := strings.Replace(exported, "enum Color", "local enum Color", 1)
	if codes, messages := against(t, exported, hidden); len(codes) != 1 || codes[0] != "error local" {
		t.Errorf("a local enum: %v %q", codes, messages)
	}
	if codes, messages := against(t, hidden, exported); len(codes) != 0 {
		t.Errorf("an enum that is no longer local: %v %q", codes, messages)
	}
}

// TestFixEdition2024 checks that a fix lands in the right place in a file the
// second compiler read.
func TestFixEdition2024(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "acme", "v1", "a.proto")
	const src = `edition = "2024";

package acme.v1;

import "google/api/resource.proto";

// 书 is a book.
message Book {
	/* 书 */ option (google.api.resource) = { type: "acme.example/Book" pattern: "books/{book}" plural: "books" };

  // The name.
  string name = 1;
}
`
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := Options{Inputs: []string{dir}, ImportPaths: []string{dir}}
	res, err := Fix(context.Background(), opts, nil, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Write(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(src, `plural: "books" }`, `plural: "books" singular: "book" }`, 1); string(got) != want {
		t.Errorf("the fixed file is\n%s", got)
	}
	if again, err := Fix(context.Background(), opts, nil, "", false); err != nil || len(again.Files()) != 0 {
		t.Errorf("fixing again changes %v, %v", again.Files(), err)
	}
}
