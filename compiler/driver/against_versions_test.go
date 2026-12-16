package driver

import (
	"strings"
	"testing"
)

// TestAgainstVersions checks a resource that two messages of two packages
// are: the loss of one is reported although the other still has it.
func TestAgainstVersions(t *testing.T) {
	const file = `syntax = "proto3";
package acme.v1;
import "google/api/resource.proto";
option (google.api.resource_definition) = {type: "a.com/Box" pattern: "boxes/{box}"};
message Item {
  option (google.api.resource) = {type: "a.com/Item" pattern: "items/{item}"};
  string name = 1;
}
message Box {
  option (google.api.resource) = {type: "a.com/Box" pattern: "boxes/{box}"};
  string name = 1;
}
`
	for name, tc := range map[string]struct{ old, new, want string }{
		"the same":        {"", "", ""},
		"a definition":    {"option (google.api.resource_definition) = {type: \"a.com/Box\" pattern: \"boxes/{box}\"};\n", "", ""},
		"the annotation":  {"  option (google.api.resource) = {type: \"a.com/Item\" pattern: \"items/{item}\"};\n", "", "error removed"},
		"another pattern": {"items/{item}", "things/{item}", "error resource-pattern"},
	} {
		codes, messages := against(t, file, strings.Replace(file, tc.old, tc.new, 1))
		if got := strings.Join(codes, ", "); got != tc.want {
			t.Errorf("%s: %s %q, want %q", name, got, messages, tc.want)
		}
	}
}
