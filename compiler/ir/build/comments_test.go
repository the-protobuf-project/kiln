package build

import (
	"testing"
	"testing/fstest"
)

// TestOneofNodes checks that a oneof has its comment, span and options, and
// a file the comment above its syntax statement.
func TestOneofNodes(t *testing.T) {
	fsys := fstest.MapFS{"a.proto": {Data: []byte(`// The file.
syntax = "proto3";
package a;
import "google/protobuf/descriptor.proto";
extend google.protobuf.OneofOptions { string union_type = 50001; }
message M {
  // The shape.
  oneof shape {
    option (union_type) = "ShapeU";
    string circle = 1;
  }
}`)}}
	m, got := codes(t, fsys, "a.proto")
	if len(got) != 0 {
		t.Fatalf("codes = %v", got)
	}
	f, _ := m.FileByPath("a.proto")
	if c := m.Files[f.Index].Comment; c != "The file." {
		t.Errorf("file comment = %q", c)
	}
	r, _ := m.Lookup("a.M")
	o := m.Messages[r.Index].Oneofs[0]
	text := m.Sources.Get("a.proto").Text
	if o.Name != "shape" || o.Comment != "The shape." || text(o.NameSpan) != "shape" || len(o.Options) != 1 ||
		o.Options[0].Name != "a.union_type" || string(o.Options[0].Raw) != "ShapeU" || text(o.Options[0].Span) == "" {
		t.Errorf("oneof = %+v", o)
	}
}
