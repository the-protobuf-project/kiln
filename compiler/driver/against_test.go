package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// base is the old version that the cases below change. PKG is the package.
const base = `syntax = "proto3";
package PKG;
import "google/api/annotations.proto";
import "google/api/client.proto";
import "google/api/field_behavior.proto";
import "google/api/resource.proto";
service Shop {
  rpc GetItem(GetItemRequest) returns (Item) {
    option (google.api.http) = {get: "/v1/{name=items/*}"};
    option (google.api.method_signature) = "name";
  }
  rpc MakeItem(Item) returns (Item) {
    option (google.api.http) = {post: "/v1/items" body: "*"};
  }
}
message GetItemRequest { string name = 1; }
message Item {
  option (google.api.resource) = {type: "a.com/Item" pattern: "items/{item}"};
  string name = 1;
  int32 size = 2;
  string note = 3;
  oneof kind { string toy = 4; string tool = 5; }
  Extra extra = 6;
  message Extra { string text = 1; }
  Color color = 7;
}
enum Color { NONE = 0; RED = 1; BLUE = 2; }
message Report { string text = 1; }
`

// against compiles the two texts and returns what the second breaks, as
// "severity code", and the messages.
func against(t *testing.T, old, now string) (codes, messages []string) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"old": old, "new": now} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "a.proto"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{Inputs: []string{filepath.Join(dir, "new")}}
	var c, found diag.Collector
	res, err := Load(context.Background(), opts, &c)
	if err != nil {
		t.Fatalf("%v: %v", err, c.All())
	}
	if err := Against(context.Background(), opts, res, filepath.Join(dir, "old"), &found); err != nil {
		t.Fatalf("%v: %v", err, found.All())
	}
	for _, d := range found.All() {
		codes = append(codes, d.Severity.String()+" "+strings.TrimPrefix(d.Code, "kiln::breaking::"))
		messages = append(messages, d.Message)
		if f := res.Sources.Get(d.Span.File); f == nil || !d.Span.IsValid() {
			t.Errorf("%s points at %s, which cannot be shown", d.Code, d.Span)
		}
	}
	return codes, messages
}

func TestAgainst(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit []string // old, new, old, new...
		want string   // the codes
		says string   // part of the first message
	}{
		{"nothing", nil, "", ""},
		{"additions", []string{"string note = 3;", "string note = 3; string more = 9;", "BLUE = 2;", "BLUE = 2; GREEN = 3;",
			"message Report", "message Fresh { string a = 1 [(google.api.field_behavior) = REQUIRED]; }\nmessage Report"}, "", ""},
		{"field removed", []string{"  string note = 3;\n", ""}, "removed", "field note of Item was removed"},
		{"field renamed", []string{"string note", "string remark"}, "renamed", "note was renamed to remark"},
		{"field renumbered", []string{"note = 3", "note = 8"}, "renumbered", "number 8, which was 3"},
		{"number reused", []string{"string note = 3", "bytes data = 3"}, "removed", "data reuses its number 3"},
		{"type", []string{"int32 size", "int64 size"}, "field-type", "is int64, which was int32"},
		{"list", []string{"int32 size", "repeated int32 size"}, "field-type", "is repeated int32"},
		{"presence", []string{"int32 size", "optional int32 size"}, "field-type", "is optional int32"},
		{"json name", []string{"note = 3", `note = 3 [json_name = "n"]`}, "field-json-name", `is "n" in JSON`},
		{"out of a oneof", []string{"string tool = 5; }", "}  string tool = 5;"}, "field-oneof", "moved out of oneof kind"},
		{"oneof renamed", []string{"oneof kind", "oneof sort"}, "field-oneof field-oneof", "in oneof sort, which was kind"},
		{"required", []string{"note = 3", "note = 3 [(google.api.field_behavior) = REQUIRED]"}, "field-behavior", "now required"},
		{"output only", []string{"note = 3", "note = 3 [(google.api.field_behavior) = OUTPUT_ONLY]"}, "field-behavior", "ignored"},
		{"required in a message nobody sends", []string{"Report { string text = 1", "Report { string text = 1 [(google.api.field_behavior) = REQUIRED]"}, "", ""},
		{"new and required", []string{"string note = 3;", "string note = 3; string more = 9 [(google.api.field_behavior) = REQUIRED];"}, "field-behavior", "new and required"},
		{"message removed", []string{"message Report { string text = 1; }\n", ""}, "removed", "message PKG.Report was removed"},
		{"a nested message and its field", []string{"  Extra extra = 6;\n  message Extra { string text = 1; }\n", ""}, "removed removed", ""},
		{"enum value removed", []string{" BLUE = 2;", ""}, "removed", "value BLUE of Color"},
		{"enum value renamed", []string{"BLUE", "NAVY"}, "renamed", "BLUE was renamed to NAVY"},
		{"method removed", []string{"  rpc MakeItem(Item) returns (Item) {\n    option (google.api.http) = {post: \"/v1/items\" body: \"*\"};\n  }\n", ""}, "removed", "method MakeItem of Shop"},
		{"method type", []string{"MakeItem(Item) returns (Item)", "MakeItem(Item) returns (stream Report)"}, "method-type", "returns stream PKG.Report, which was PKG.Item"},
		{"another path", []string{"/v1/items", "/v1/things"}, "method-http", "no longer answers POST /v1/items"},
		{"another path variable", []string{"{name=items/*}", "{name=items/**}"}, "method-http", "no longer answers GET"},
		{"body", []string{` body: "*"`, ""}, "method-http", "is nothing, which was the whole request"},
		{"signature", []string{"    option (google.api.method_signature) = \"name\";\n", ""}, "method-signature", `"name"`},
		{"pattern", []string{"items/{item}", "things/{item}"}, "resource-pattern", "items/{item}"},
		{"resource type", []string{"a.com/Item", "b.com/Item"}, "removed", "resource type a.com/Item"},
	} {
		for pkg, severity := range map[string]string{"acme.shop.v1": "error ", "acme.shop.v1beta1": "warning "} {
			t.Run(tc.name+"/"+pkg, func(t *testing.T) {
				put := strings.NewReplacer("PKG", pkg).Replace
				codes, messages := against(t, put(base), put(strings.NewReplacer(tc.edit...).Replace(base)))
				var want []string
				for _, code := range strings.Fields(tc.want) {
					want = append(want, severity+code)
				}
				if strings.Join(codes, ", ") != strings.Join(want, ", ") {
					t.Fatalf("got %v %q", codes, messages)
				}
				if len(messages) > 0 && !strings.Contains(messages[0], put(tc.says)) {
					t.Errorf("says %q", messages[0])
				}
			})
		}
	}
}
