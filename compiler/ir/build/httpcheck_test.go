package build

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// notes is a request message with a field of each kind a binding can name.
const notes = `
message Note { string name = 1; string title = 2; }
message NoteRequest {
  string name = 1;
  string title = 2;
  repeated string tags = 3;
  map<string, string> labels = 4;
  Note note = 5;
  repeated Note notes = 6;
  google.protobuf.Timestamp when = 7;
}`

// httpErrors builds a service of the given methods and returns the message
// of each error it reports.
func httpErrors(t *testing.T, methods string) []string {
	t.Helper()
	fsys := fstest.MapFS{"a.proto": {Data: []byte(`syntax = "proto3";
package a;
import "google/api/annotations.proto";
import "google/protobuf/timestamp.proto";
service Notes {` + methods + "}" + notes)}}
	files, set := compile(t, fsys, "a.proto")
	var c diag.Collector
	verify(t, Module(files, set, &c))
	var out []string
	for _, d := range c.All() {
		if d.Code != CodeOption || d.Severity != diag.Error {
			t.Errorf("diagnostic %v", d)
		}
		out = append(out, d.Message)
	}
	return out
}

func rpc(name, rule string) string {
	return "rpc " + name + "(NoteRequest) returns (Note) { option (google.api.http) = {" + rule + "}; }\n"
}

// TestHTTPFaults checks that each binding no server can serve is an error
// that names the method and says what is wrong.
func TestHTTPFaults(t *testing.T) {
	tests := []struct{ rule, want string }{
		{`get: "/v1/notes/{note_id}"`, `path variable "note_id" names no field of a.NoteRequest`},
		{`get: "/v1/{labels}"`, "binds the map field a.NoteRequest.labels"},
		{`get: "/v1/{tags}"`, "binds the repeated field a.NoteRequest.tags"},
		{`get: "/v1/{note}"`, "binds the message field a.NoteRequest.note"},
		{`get: "/v1/{title.x}"`, "passes through a.NoteRequest.title, which is not a message"},
		{`get: "/v1/{notes.name}"`, "binds the repeated field a.NoteRequest.notes"},
		{`get: "/v1/{note.missing}"`, `names no field of a.Note`},
		{`post: "/v1/notes:a" body: "missing"`, `body "missing" names no field of a.NoteRequest`},
		{`post: "/v1/notes:c" body: "note.title"`, `body "note.title" is a nested path`},
		{`get: "/v1/notes:d" response_body: "missing"`, `response_body "missing" names no field of a.Note`},
		{`get: "/v1/notes:d" response_body: "note.name"`, `response_body "note.name" is a nested path`},
		{`body: "*"`, "has a rule with no pattern"},
		{`get: ""`, "the path is empty"},
		{`get: "v1/notes"`, `GET "v1/notes": `},
		{`get: "/v1/a" additional_bindings {get: "/v1/{nope}"}`, `additional binding GET "/v1/{nope}"`},
	}
	for _, tt := range tests {
		got := httpErrors(t, rpc("Get", tt.rule))
		if len(got) != 1 || !strings.Contains(got[0], "a.Notes.Get") || !strings.Contains(got[0], tt.want) {
			t.Errorf("%s: errors = %q, want one with %q", tt.rule, got, tt.want)
		}
	}
}

// TestHTTPConflicts checks that two bindings of a service that match the
// same requests are an error, in one method or in two, and that a more
// specific binding or another verb is not.
func TestHTTPConflicts(t *testing.T) {
	got := httpErrors(t, rpc("One", `get: "/v1/{name=notes/*}"`)+rpc("Two", `get: "/v1/{title=notes/*}"`)+
		rpc("Three", `get: "/v1/x" additional_bindings {get: "/v1/x"}`))
	if len(got) != 2 || !strings.Contains(got[0], "a.Notes.One binding 0") || !strings.Contains(got[0], "a.Notes.Two binding 0") ||
		!strings.Contains(got[1], "a.Notes.Three binding 1") {
		t.Errorf("errors = %q", got)
	}
	if got := httpErrors(t, rpc("One", `get: "/v1/{name=notes/*}"`)+rpc("Two", `get: "/v1/notes/special"`)+
		rpc("Three", `delete: "/v1/{name=notes/*}"`)); len(got) != 0 {
		t.Errorf("errors = %q", got)
	}
}

// TestHTTPAllowed checks bindings that google/api/http.proto allows: a body
// of any type at the top level, a nested path variable, a well-known type in
// the path, a custom verb, and a client-streaming method.
func TestHTTPAllowed(t *testing.T) {
	methods := rpc("A", `post: "/v1/a" body: "title"`) + rpc("B", `post: "/v1/b" body: "tags"`) +
		rpc("C", `post: "/v1/c" body: "labels"`) + rpc("D", `get: "/v1/{note.name=notes/*}"`) +
		rpc("E", `get: "/v1/when/{when}"`) + rpc("F", `custom: {kind: "HEAD" path: "/v1/f"}`) +
		rpc("G", `get: "/v1/g" response_body: "title"`) +
		"rpc H(stream NoteRequest) returns (Note) { option (google.api.http) = {post: \"/v1/h\" body: \"*\"}; }\n"
	if got := httpErrors(t, methods); len(got) != 0 {
		t.Errorf("errors = %q", got)
	}
}
