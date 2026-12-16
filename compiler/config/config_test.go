package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

const good = `# pinned
edition: 2026
overlay:
  - match: acme.library.v1.LibraryService.Get*
    set:
      aip.read_only: false
      mcp.cache_ttl: 30s
      wire.max_size: 64
  - match: library.acme.com/Book
    set: {aip.stored: true}
`

func TestParse(t *testing.T) {
	var c diag.Collector
	set := source.NewSet()
	cfg, ok := Parse("kiln.yaml", []byte(good), set, &c)
	if !ok {
		t.Fatalf("Parse failed: %v", c.All())
	}
	if cfg.Edition != 2026 || len(cfg.Overlay) != 2 || cfg.Path != "kiln.yaml" {
		t.Fatalf("cfg = %+v", cfg)
	}
	first := cfg.Overlay[0]
	if first.Match != "acme.library.v1.LibraryService.Get*" || first.MatchSpan.String() != "kiln.yaml:4:12" {
		t.Errorf("match = %q at %s", first.Match, first.MatchSpan)
	}
	want := []Setting{{Key: "aip.read_only", Value: false}, {Key: "mcp.cache_ttl", Value: "30s"}, {Key: "wire.max_size", Value: 64}}
	for i, s := range first.Set {
		if s.Key != want[i].Key || s.Value != want[i].Value {
			t.Errorf("setting %d = %+v, want %+v", i, s, want[i])
		}
	}
	if got := set.Get("kiln.yaml").Text(first.Set[1].Span); got != "30s" {
		t.Errorf("the span of a value covers %q", got)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct{ name, src, code, want string }{
		{"not yaml", "edition: [", CodeSyntax, "not valid YAML"},
		{"not a mapping", "- a\n", CodeBadValue, "must be a mapping"},
		{"unknown key", "plugins: []\n", CodeUnknownKey, `no setting "plugins"`},
		{"bad edition", "edition: soon\n", CodeBadValue, "must be a year"},
		{"overlay not a list", "overlay: {}\n", CodeBadValue, "must be a list"},
		{"rule without match", "overlay:\n  - set: {a.b: 1}\n", CodeBadValue, "needs a match"},
		{"unknown rule key", "overlay:\n  - match: a\n    when: now\n", CodeUnknownKey, `no setting "when"`},
		{"set not a mapping", "overlay:\n  - match: a\n    set: 3\n", CodeBadValue, "must be a mapping"},
		{"value not a scalar", "overlay:\n  - match: a\n    set: {a.b: [1]}\n", CodeBadValue, "must be true or false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var c diag.Collector
			if _, ok := Parse("kiln.yaml", []byte(tc.src), nil, &c); ok {
				t.Fatal("Parse accepted bad input")
			}
			all := c.All()
			if len(all) == 0 || all[0].Code != tc.code || !strings.Contains(all[0].Message, tc.want) {
				t.Fatalf("want %s containing %q, got %v", tc.code, tc.want, all)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var c diag.Collector
	if cfg, ok := Load("", nil, nil, &c); !ok || cfg.Edition != 0 || cfg.Path != "" {
		t.Fatalf("no file should give the zero File: %+v %v", cfg, c.All())
	}
	if _, ok := Load("missing.yaml", nil, nil, &c); ok || c.All()[0].Code != CodeRead {
		t.Fatalf("a named file that is missing should be an error: %v", c.All())
	}
	if err := os.WriteFile(filepath.Join(dir, Name), []byte("edition: 2027\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, ok := Load("", nil, nil, &c); !ok || cfg.Edition != 2027 {
		t.Fatalf("kiln.yaml in the working directory was not read: %+v", cfg)
	}
	if cfg, ok := Parse("kiln.yaml", nil, nil, &c); !ok || cfg.Edition != 0 {
		t.Fatal("an empty file should parse")
	}
}
