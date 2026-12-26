package build

import (
	"slices"
	"testing"
	"testing/fstest"
)

// TestOperationTypes checks that the types of operation_info resolve as
// protobuf resolves a type name, and that one that names no message does
// not.
func TestOperationTypes(t *testing.T) {
	fsys := fstest.MapFS{"a.proto": {Data: []byte(`syntax = "proto3";
package example.v1;
import "google/longrunning/operations.proto";
service Jobs {
  rpc A(Job) returns (google.longrunning.Operation) { option (google.longrunning.operation_info) = {response_type: "Job" metadata_type: "v1.Meta"}; }
  rpc B(Job) returns (google.longrunning.Operation) { option (google.longrunning.operation_info) = {response_type: ".example.v1.Job" metadata_type: "google.protobuf.Empty"}; }
  rpc C(Job) returns (google.longrunning.Operation) { option (google.longrunning.operation_info) = {response_type: "Missing" metadata_type: ".Meta"}; }
}
message Job { string name = 1; }
message Meta { string state = 1; }`)}}
	m, got := codes(t, fsys, "a.proto")
	if len(got) != 0 {
		t.Fatalf("codes = %v", got)
	}
	name := func(r interface{ IsZero() bool }, idx uint32) string {
		if r.IsZero() {
			return ""
		}
		return m.Messages[idx].Name
	}
	want := map[string][2]string{
		"example.v1.Jobs.A": {"example.v1.Job", "example.v1.Meta"},
		"example.v1.Jobs.B": {"example.v1.Job", "google.protobuf.Empty"},
		"example.v1.Jobs.C": {"", ""},
	}
	for _, x := range m.Methods {
		lr := x.LongRunning
		if w, ok := want[x.Name]; ok && (lr == nil || name(lr.Response, lr.Response.Index) != w[0] || name(lr.Metadata, lr.Metadata.Index) != w[1]) {
			t.Errorf("%s: %+v, want %v", x.Name, lr, w)
		}
	}
}

// TestResourceMembers checks that name_field, history and style are read,
// from a message and from a file, the styles packed or not.
func TestResourceMembers(t *testing.T) {
	fsys := fstest.MapFS{"a.proto": {Data: []byte(`syntax = "proto3";
package a;
import "google/api/resource.proto";
option (google.api.resource_definition) = {type: "x.com/Shelf" pattern: "shelves/{shelf}" name_field: "path" history: FUTURE_MULTI_PATTERN};
message Book {
  option (google.api.resource) = {type: "x.com/Book" pattern: "books/{book}" name_field: "path"
    history: ORIGINALLY_SINGLE_PATTERN style: DECLARATIVE_FRIENDLY style: DECLARATIVE_FRIENDLY};
  string path = 1;
}`)}}
	m, got := codes(t, fsys, "a.proto")
	if len(got) != 0 {
		t.Fatalf("codes = %v", got)
	}
	book, _ := m.Resource("x.com/Book")
	shelf, _ := m.Resource("x.com/Shelf")
	b, s := m.Resources[book.Index], m.Resources[shelf.Index]
	if b.NameField != "path" || b.History != "ORIGINALLY_SINGLE_PATTERN" || !slices.Equal(b.Style, []string{"DECLARATIVE_FRIENDLY", "DECLARATIVE_FRIENDLY"}) {
		t.Errorf("Book = %+v", b)
	}
	if s.NameField != "path" || s.History != "FUTURE_MULTI_PATTERN" || s.Style != nil {
		t.Errorf("Shelf = %+v", s)
	}
}
