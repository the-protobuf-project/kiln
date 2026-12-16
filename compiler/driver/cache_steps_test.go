package driver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// baseProto and topProto are two files in which what a rule finds in topProto depends
// on baseProto: the HTTP path of a method must match the pattern of the resource that
// its request names, and the resource is in baseProto.
const (
	baseProto = `syntax = "proto3";
package acme.base.v1;
import "google/api/resource.proto";
// A base.
message Base {
  option (google.api.resource) = { type: "acme.com/Base" pattern: "bases/{base}" };
  // Its name.
  string name = 1;
}
`
	topProto = `syntax = "proto3";
package acme.top.v1;
import "acme/base/v1/base.proto";
import "google/api/annotations.proto";
import "google/api/client.proto";
import "google/api/field_behavior.proto";
import "google/api/resource.proto";
// Tops.
service TopService {
  option (google.api.default_host) = "top.acme.com";
  // Gets a base.
  rpc GetBase(GetBaseRequest) returns (acme.base.v1.Base) {
    option (google.api.http) = { get: "/v1/{name=bases/*}" };
    option (google.api.method_signature) = "name";
  }
}
// The request.
message GetBaseRequest {
  // The base.
  string name = 1 [(google.api.field_behavior) = REQUIRED, (google.api.resource_reference).type = "acme.com/Base"];
}
`
)

// TestCacheSteps makes the changes that a cache gets wrong most easily, one
// after the other, and checks each answer against a compile without a cache.
func TestCacheSteps(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "acme/base/v1/base.proto")
	for path, text := range map[string]string{basePath: baseProto, filepath.Join(dir, "acme/top/v1/top.proto"): topProto} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cold := Options{Inputs: []string{dir}, ImportPaths: []string{dir}}
	cached := cold
	cached.Cache = NewCache()
	steps := []struct {
		name, text string
	}{
		{"as on disk", baseProto},
		{"only an import changes", strings.Replace(baseProto, "bases/{base}", "things/{thing}", 1)},
		{"back", baseProto},
		{"a text of the same length", strings.Replace(baseProto, "Its name", "Its nome", 1)},
		{"an error", strings.Replace(baseProto, "string name", "strin name", 1)},
		{"back again", baseProto},
	}
	var before string
	for _, step := range steps {
		cold.Replace = map[string][]byte{basePath: []byte(step.text)}
		cached.Replace = map[string][]byte{basePath: []byte(step.text)}
		got := outcome(t, cached)
		if want := outcome(t, cold); got != want {
			t.Fatalf("%s: with a cache\n%s\nwithout\n%s", step.name, got, want)
		}
		if got == before {
			t.Errorf("%s: nothing changed, so the step tests nothing", step.name)
		}
		before = got
	}
}
