package build

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// generated returns the text of a proto file with n resources. Each has a
// message of a dozen annotated fields, a nested message, an enum, three
// request messages and three methods with HTTP rules.
func generated(n int) []byte {
	var b strings.Builder
	b.WriteString(`syntax = "proto3";

package bench.v1;

import "google/api/annotations.proto";
import "google/api/client.proto";
import "google/api/field_behavior.proto";
import "google/api/resource.proto";

option java_package = "com.bench.v1";
option java_multiple_files = true;
`)
	for i := range n {
		fmt.Fprintf(&b, `
// Thing%[1]d is one of many things.
// It exists to be compiled.
message Thing%[1]d {
  option (google.api.resource) = {
    type: "bench.example.com/Thing%[1]d"
    pattern: "projects/{project}/things%[1]d/{thing%[1]d}"
    singular: "thing%[1]d"
    plural: "things%[1]d"
  };

  // How far along the thing is.
  enum State {
    STATE_UNSPECIFIED = 0;
    ACTIVE = 1;
    DELETED = 2 [deprecated = true];
  }

  // Where the thing is.
  message Place {
    double latitude = 1;
    double longitude = 2;
  }

  // The resource name.
  string name = 1 [(google.api.field_behavior) = IDENTIFIER];
  // The name people see.
  string display_name = 2 [(google.api.field_behavior) = REQUIRED];
  State state = 3 [(google.api.field_behavior) = OUTPUT_ONLY];
  Place place = 4;
  map<string, string> labels = 5;
  repeated string tags = 6 [(google.api.field_behavior) = OPTIONAL, (google.api.field_behavior) = UNORDERED_LIST];
  optional int64 size_bytes = 7;
  oneof source {
    string uri = 8;
    bytes inline = 9;
  }
  string parent = 10 [(google.api.resource_reference).child_type = "bench.example.com/Thing%[1]d"];
  bool legacy = 11 [deprecated = true];
  map<string, Place> places = 12;
}

message GetThing%[1]dRequest {
  // The thing to get.
  string name = 1 [(google.api.field_behavior) = REQUIRED, (google.api.resource_reference).type = "bench.example.com/Thing%[1]d"];
}

message ListThings%[1]dRequest {
  string parent = 1 [(google.api.field_behavior) = REQUIRED];
  int32 page_size = 2;
  string page_token = 3;
}

message ListThings%[1]dResponse {
  repeated Thing%[1]d things = 1;
  string next_page_token = 2;
}

service Thing%[1]dService {
  option (google.api.default_host) = "bench.example.com";

  // Gets a thing.
  rpc GetThing%[1]d(GetThing%[1]dRequest) returns (Thing%[1]d) {
    option (google.api.http) = {get: "/v1/{name=projects/*/things%[1]d/*}"};
    option (google.api.method_signature) = "name";
  }
  rpc ListThings%[1]d(ListThings%[1]dRequest) returns (ListThings%[1]dResponse) {
    option (google.api.http) = {get: "/v1/{parent=projects/*}/things%[1]d"};
  }
  rpc UpdateThing%[1]d(Thing%[1]d) returns (Thing%[1]d) {
    option (google.api.http) = {
      patch: "/v1/{name=projects/*/things%[1]d/*}"
      body: "*"
      additional_bindings {put: "/v1/things%[1]d" body: "*"}
    };
  }
}
`, i)
	}
	return []byte(b.String())
}

// BenchmarkModule builds a generated file of 200 resources: 1000
// messages, 4200 fields and 600 methods. MB/s is measured against the
// size of the proto text.
func BenchmarkModule(b *testing.B) {
	text := generated(200)
	files, set := compile(b, fstest.MapFS{"bench/v1/bench.proto": {Data: text}}, "bench/v1/bench.proto")
	m := mustBuild(b, files, set)
	b.Logf("%d bytes of proto: %d messages, %d fields, %d methods, %d resources",
		len(text), len(m.Messages), len(m.Fields), len(m.Methods), len(m.Resources))
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		Module(files, set, diag.Discard)
	}
}
