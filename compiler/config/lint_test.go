package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

func TestLint(t *testing.T) {
	var c diag.Collector
	cfg, ok := Parse("kiln.yaml", []byte("lint:\n  core: deny\n  core::0215::x: {level: allow, reason: not ours}\n"), nil, &c)
	if !ok || len(cfg.Lint) != 2 {
		t.Fatalf("%+v, %v", cfg, c.All())
	}
	if got := cfg.Lint[1].Span.String(); got != "kiln.yaml:3:3" {
		t.Errorf("the rule is at %s", got)
	}
	for i := range cfg.Lint {
		cfg.Lint[i].Span = source.Span{}
	}
	if want := []LintLevel{{Rule: "core", Level: "deny"}, {Rule: "core::0215::x", Level: "allow", Reason: "not ours"}}; !reflect.DeepEqual(cfg.Lint, want) {
		t.Errorf("got %+v", cfg.Lint)
	}
	for text, code := range map[string]string{
		"lint: [core]\n":                  CodeBadValue,
		"lint: {core: [deny]}\n":          CodeBadValue,
		"lint: {core: {level: [deny]}}\n": CodeBadValue,
		"lint: {core: {levels: deny}}\n":  CodeUnknownKey,
	} {
		var c diag.Collector
		if _, ok := Parse("kiln.yaml", []byte(text), nil, &c); ok || c.All()[0].Code != code {
			t.Errorf("%s: %v", text, c.All())
		}
	}
}

// TestLoadReplaced checks that Load prefers the text it is given and still
// knows where the file is.
func TestLoadReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), Name)
	if err := os.WriteFile(path, []byte("edition: 2026\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var c diag.Collector
	set := source.NewSet()
	cfg, ok := Load(path, map[string][]byte{path: []byte("edition: 2027\n")}, set, &c)
	if !ok || cfg.Edition != 2027 || set.Get(path).Disk != path {
		t.Errorf("%+v, %v", cfg, c.All())
	}
}
