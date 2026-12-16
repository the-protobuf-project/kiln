package driver

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// TestAcceptVersions checks that an entry for one version of an API does not
// accept the same break in another, although both have the resource type.
func TestAcceptVersions(t *testing.T) {
	const file = `syntax = "proto3";
package PKG;
import "google/api/resource.proto";
message Item {
  option (google.api.resource) = {type: "a.com/Item" pattern: "items/{item}"};
  string name = 1;
}
`
	v1, v2 := strings.ReplaceAll(file, "PKG", "s.v1"), strings.ReplaceAll(file, "PKG", "s.v2")
	opts, rev := accepting(t, v1, strings.Replace(v1, "items/", "things/", 1), "resource-pattern s.v2.Item")
	for dir, text := range map[string]string{rev: v2, opts.Inputs[0]: strings.Replace(v2, "items/", "things/", 1)} {
		if err := os.WriteFile(dir+"/b.proto", []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	all := since(t, opts, rev)
	if len(all) != 2 || all[0].Severity != diag.Error || all[1].Severity != diag.Note || all[1].Span.File != "b.proto" {
		t.Errorf("got %v", all)
	}
}

// TestAcceptHelp checks that one break of a run says how to accept it, and
// that it is an error when there is one.
func TestAcceptHelp(t *testing.T) {
	old := strings.ReplaceAll(base, "PKG", "s.v1")
	now := strings.NewReplacer("string name = 1;\n", "string title = 1;\n", "int32 size", "int64 size", "string note", "string remark").Replace(old)
	opts, rev := accepting(t, old, now, "renamed s.v1.Item.name")
	var helps []string
	for _, d := range since(t, opts, rev) {
		if d.Help != "" {
			helps = append(helps, d.Code+" "+d.Help)
		}
	}
	if len(helps) != 1 || !strings.HasPrefix(helps[0], "kiln::breaking::field-type") || !strings.Contains(helps[0], "{break: field-type, node: s.v1.Item.size, ") {
		t.Errorf("got %q", helps)
	}
}

// TestFixAccept checks that --fix deletes the entries that accept nothing,
// only those, and only when there is a version to compare with.
func TestFixAccept(t *testing.T) {
	old := strings.ReplaceAll(base, "PKG", "s.v1")
	opts, rev := accepting(t, old, strings.Replace(old, "string note", "string remark", 1),
		"removed s.v1.Item.size", "renamed s.v1.Item.note", "renamed s.v1.Item.note", "removed other.v1.Book")
	fixed := func(rev string) string {
		t.Helper()
		res, err := Fix(context.Background(), opts, nil, rev, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := res.Write(); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(opts.Config)
		if err != nil {
			t.Fatal(err)
		}
		return string(got)
	}
	before, _ := os.ReadFile(opts.Config)
	if got := fixed(""); got != string(before) {
		t.Errorf("without a version:\n%s", got)
	}
	const want = "# Ours.\nagainst:\n  accept:\n" +
		"    - break: renamed\n      node: s.v1.Item.note\n      reason: As agreed.\n" +
		"    - break: removed\n      node: other.v1.Book\n      reason: As agreed.\n"
	for range 2 {
		if got := fixed(rev); got != want {
			t.Errorf("got:\n%s", got)
		}
	}
}
