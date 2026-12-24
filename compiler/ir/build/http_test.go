package build

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// TestNestedBindings checks that an additional_bindings inside another is
// an error that names the method and both bindings, and is not a rule of
// the method.
func TestNestedBindings(t *testing.T) {
	fsys := fstest.MapFS{"a.proto": {Data: []byte(`syntax = "proto3";
package a;
import "google/api/annotations.proto";
service Things {
  rpc GetThing(Thing) returns (Thing) {
    option (google.api.http) = {
      get: "/v1/a"
      additional_bindings {
        get: "/v1/b"
        additional_bindings {get: "/v1/c"}
      }
      additional_bindings {post: "/v1/d" body: "*"}
    };
  }
}
message Thing { string name = 1; }`)}}
	files, set := compile(t, fsys, "a.proto")
	var c diag.Collector
	m := Module(files, set, &c)
	verify(t, m)
	all := c.All()
	if len(all) != 1 || all[0].Code != CodeOption || all[0].Severity != diag.Error {
		t.Fatalf("diagnostics = %v", all)
	}
	for _, want := range []string{"a.Things.GetThing", "GET /v1/b", "GET /v1/c"} {
		if !strings.Contains(all[0].Message, want) {
			t.Errorf("message %q does not name %s", all[0].Message, want)
		}
	}
	var paths []string
	for _, r := range m.Methods[0].HTTP {
		paths = append(paths, r.Verb+" "+r.Path)
	}
	if got := strings.Join(paths, ", "); got != "GET /v1/a, GET /v1/b, POST /v1/d" {
		t.Errorf("rules = %s", got)
	}
}
