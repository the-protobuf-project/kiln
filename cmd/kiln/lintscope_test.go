package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// head is the start of each test file, with the options AIP-191 asks for.
const head = `
option go_package = "example.com/x/v1;xv1";
option java_multiple_files = true;
option java_outer_classname = "XProto";
option java_package = "com.x.v1";
`

// TestLintScope checks the two places where an AIP rule cannot apply (#27,
// #28), and that the rules still run everywhere else.
func TestLintScope(t *testing.T) {
	for _, c := range []struct {
		name, proto string
		want, not   []string
	}{{
		name: "a commented group passes has-comments",
		proto: "syntax = \"proto2\";\n// x.v1.\npackage x.v1;\n" + head +
			"// A shelf.\nmessage Shelf {\n  // Where it stands.\n  optional group Location = 1 {\n    // The floor.\n    optional int32 floor = 2;\n  }\n}\n",
		want: []string{"core::0191::proto-version"},
		not:  []string{"has-comments"},
	}, {
		name: "a group with no comment is reported once on its message",
		proto: "syntax = \"proto2\";\n// x.v1.\npackage x.v1;\n" + head +
			"// A shelf.\nmessage Shelf {\n  optional group Location = 1 {\n    // The floor.\n    optional int32 floor = 2;\n  }\n}\n",
		want: []string{`Missing comment over "Location"`},
		not:  []string{`Missing comment over "location"`},
	}, {
		name: "a file of editions features is not held to proto3",
		proto: "edition = \"2023\";\n// x.v1.\npackage x.v1;\nimport \"google/protobuf/descriptor.proto\";\n" + head +
			"extend google.protobuf.FeatureSet {\n  // Features of a plugin.\n  Features example = 9995;\n}\n" +
			"// Features of a plugin.\nmessage Features {\n  // A switch.\n  bool brief = 1 [\n    retention = RETENTION_RUNTIME,\n    targets = TARGET_TYPE_FILE,\n" +
			"    feature_support = {edition_introduced: EDITION_2023},\n    edition_defaults = {edition: EDITION_LEGACY, value: \"false\"}\n  ];\n}\n",
		not: []string{"proto-version", "error"},
	}, {
		name: "an API in edition 2023 is still held to proto3",
		proto: "edition = \"2023\";\n// x.v1.\npackage x.v1;\n" + head +
			"// A shelf.\nmessage Shelf {\n  // The shelf's title.\n  string title = 1;\n}\n",
		want: []string{"core::0191::proto-version"},
	}} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "x", "v1", "x.proto")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(c.proto), 0o644); err != nil {
				t.Fatal(err)
			}
			_, _, errs := kiln("-D", "warnings", "-I", dir, filepath.Join(dir, "x"))
			for _, w := range c.want {
				if !strings.Contains(errs, w) {
					t.Errorf("no %q in:\n%s", w, errs)
				}
			}
			for _, n := range c.not {
				if strings.Contains(errs, n) {
					t.Errorf("%q in:\n%s", n, errs)
				}
			}
		})
	}
}
