package driver

import (
	"strings"
	"testing"
)

// lro is a service with a long-running method, whose operation types are
// found by name.
const lro = `syntax = "proto3";
package acme.shop.v1;
import "google/api/annotations.proto";
import "google/longrunning/operations.proto";
service Shop {
  rpc Bake(BakeRequest) returns (google.longrunning.Operation) {
    option (google.api.http) = {post: "/v1/bakes" body: "*"};
    option (google.longrunning.operation_info) = {response_type: "Bread" metadata_type: "BakeMetadata"};
  }
}
message BakeRequest { string flour = 1; }
// HERE
message Bread { string crust = 1; }
message BakeMetadata { int32 percent = 1; }
message Cake { string icing = 1; }
`

// TestAgainstOperation checks that an operation whose types moved within
// the file is no break, and that one whose types changed is.
func TestAgainstOperation(t *testing.T) {
	moved := strings.Replace(lro, "// HERE", "message Crumb { string size = 1; }", 1)
	if codes, messages := against(t, lro, moved); len(codes) != 0 {
		t.Errorf("a message added before the operation's types: %v %q", codes, messages)
	}
	for _, edit := range []string{`response_type: "Cake"`, `metadata_type: "Cake"`} {
		field, _, _ := strings.Cut(edit, ":")
		changed := strings.NewReplacer(field+`: "Bread"`, edit, field+`: "BakeMetadata"`, edit).Replace(lro)
		codes, messages := against(t, lro, changed)
		if strings.Join(codes, ",") != "error method-type" || !strings.Contains(messages[0], "operation of method Bake") {
			t.Errorf("%s: %v %q", edit, codes, messages)
		}
	}
}
