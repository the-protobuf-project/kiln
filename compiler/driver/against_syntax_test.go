package driver

import (
	"strings"
	"testing"
)

// legacy is a proto2 file, and edition the same thing in edition 2023.
const legacy = `syntax = "proto2";
package acme.v1;
message Item {
  extensions 100 to 199;
  required string name = 1;
  optional int32 size = 2 [default = 5];
  repeated int32 loose = 3;
  optional group Extra = 4 { optional bool on = 1; }
  optional Color color = 5;
}
enum Color { RED = 1; }
extend Item { optional string hint = 100; }
`

const edition = `edition = "2023";
package acme.v1;
message Item {
  extensions 100 to 199;
  string name = 1 [features.field_presence = LEGACY_REQUIRED];
  int32 size = 2 [default = 5];
  repeated int32 loose = 3 [features.repeated_field_encoding = EXPANDED];
  message Extra { bool on = 1; }
  Extra extra = 4 [features.message_encoding = DELIMITED];
  Color color = 5;
}
enum Color { option features.enum_type = CLOSED; RED = 1; }
extend Item { string hint = 100; }
`

func TestAgainstSyntax(t *testing.T) {
	if codes, messages := against(t, legacy, edition); len(codes) != 0 {
		t.Errorf("moving to an edition breaks %v %q", codes, messages)
	}
	for _, tc := range []struct{ name, old, new, want, says string }{
		{"no longer required", "required string", "optional string", "field-required", "no longer required"},
		{"required", "optional int32", "required int32", "field-required", "size is now required"},
		{"a new required field", "  optional Color", "  required bool ok = 9;\n  optional Color", "field-required", "ok is new and required"},
		{"default", "default = 5", "default = 6", "field-default", `the default "6", which was the default "5"`},
		{"no default", " [default = 5]", "", "field-default", "has no default"},
		{"packed", "loose = 3", "loose = 3 [packed = true]", "", ""},
		{"extension range", "100 to 199", "100 to 150", "removed", "extensions 100 to 199"},
		{"split extension range", "extensions 100 to 199", "extensions 150 to 200, 100 to 149", "", ""},
		{"extension removed", "extend Item { optional string hint = 100; }\n", "", "removed", "extension acme.v1.hint"},
		{"extension type", "string hint", "bytes hint", "field-type", "hint is optional bytes"},
		{"extension number", "hint = 100", "hint = 101", "renumbered", "number 101, which was 100"},
		{"not a group", "optional group Extra = 4 { optional bool on = 1; }", "message Extra { optional bool on = 1; }\n  optional Extra extra = 4;", "field-type", "which was group acme.v1.Item.Extra"},
	} {
		codes, messages := against(t, legacy, strings.Replace(legacy, tc.old, tc.new, 1))
		if got := strings.Join(codes, ", "); strings.TrimPrefix(got, "error ") != tc.want {
			t.Errorf("%s: %s %q, want %q", tc.name, got, messages, tc.want)
		} else if tc.want != "" && !strings.Contains(messages[0], tc.says) {
			t.Errorf("%s says %q", tc.name, messages[0])
		}
	}
	opened := strings.Replace(edition, "option features.enum_type = CLOSED; RED = 1;", "NONE = 0; RED = 1;", 1)
	if codes, messages := against(t, edition, opened); len(codes) != 1 || codes[0] != "error enum-closed" {
		t.Errorf("an opened enum: %v %q", codes, messages)
	}
}
