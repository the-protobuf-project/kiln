package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writer is a file of package x.v1 that the second file of each case
// imports; %s is its syntax line and options.
const writer = `// x.v1.
package x.v1;

import "google/api/field_behavior.proto";
import "google/api/resource.proto";

option java_package = "com.x.v1";

// A writer.
message Writer {
  option (google.api.resource) = {
    type: "x.example.com/Writer"
    pattern: "writers/{writer}"
    singular: "writer"
    plural: "writers"
  };

  // The resource name of the writer.
  string name = 1 [(google.api.field_behavior) = IDENTIFIER];
}
`

// shelf is the file of package x.v1 that imports writer.
const shelf = `// x.v1.
package x.v1;

import "x/v1/a.proto";

option java_package = "com.x.v1";

// A shelf of books.
message Shelf {
  // The writers with a book on the shelf.
  repeated Writer writers = 1;
}
`

// TestJavaMultipleFiles checks that core::0191::file-option-consistency
// counts an edition 2024 file as java_multiple_files = true, which is what
// it means there, both ways, and still checks the other options (#34).
func TestJavaMultipleFiles(t *testing.T) {
	const rule = "core::0191::file-option-consistency"
	for _, c := range []struct {
		name, a, b string
		reported   bool
	}{
		{"proto3 true and edition 2024 agree", "syntax = \"proto3\";\noption java_multiple_files = true;\n", "edition = \"2024\";\n", false},
		{"edition 2023 false and edition 2024 disagree", "edition = \"2023\";\noption java_multiple_files = false;\n", "edition = \"2024\";\n", true},
		{"edition 2023 true and edition 2024 agree", "edition = \"2023\";\noption java_multiple_files = true;\n", "edition = \"2024\";\n", false},
		{"a disabling comment still has no effect", "// api-linter: core::0191::file-option-consistency=disabled\nedition = \"2023\";\noption java_multiple_files = false;\n", "// api-linter: core::0191::file-option-consistency=disabled\nedition = \"2024\";\n", true},
		{"edition 2024 still checks the other options", "syntax = \"proto3\";\noption java_multiple_files = true;\noption ruby_package = \"X::V1\";\n", "edition = \"2024\";\n", true},
		{"proto3 true and proto3 unset disagree", "syntax = \"proto3\";\noption java_multiple_files = true;\n", "syntax = \"proto3\";\n", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			pkg := filepath.Join(dir, "x", "v1")
			if err := os.MkdirAll(pkg, 0o755); err != nil {
				t.Fatal(err)
			}
			for name, text := range map[string]string{"a.proto": c.a + writer, "b.proto": c.b + shelf} {
				if err := os.WriteFile(filepath.Join(pkg, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, _, errs := kiln("-D", "warnings", "-I", dir, pkg)
			if strings.Contains(errs, rule) != c.reported {
				t.Errorf("want %s reported %v, got:\n%s", rule, c.reported, errs)
			}
		})
	}
}
