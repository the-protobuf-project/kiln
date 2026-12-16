package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/lint/apilinter"
	"github.com/the-protobuf-project/kiln/compiler/lint/rules"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// other is a package that the files of these tests use.
const other = `syntax = "proto3";
package acme.other.v1;
message Other {}
`

// java keeps the rules about Java quiet.
const java = `option java_multiple_files = true;
option java_outer_classname = "InProto";
option java_package = "com.acme.lint.v1";
`

// load compiles in.proto with body and kiln.yaml with config.
func load(t *testing.T, body, config string) (*Result, *diag.Collector) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("deps/other.proto", other)
	in := write("src/in.proto", "syntax = \"proto3\";\npackage acme.lint.v1;\nimport \"other.proto\";\n"+java+body)
	opts := Options{Inputs: []string{in}, ImportPaths: []string{filepath.Join(dir, "src"), filepath.Join(dir, "deps")}}
	opts.Config = write("kiln.yaml", config)
	c := &diag.Collector{}
	res, err := Load(context.Background(), opts, c)
	if err != nil {
		t.Fatalf("%v: %v", err, c.All())
	}
	return res, c
}

const uses = `
// Uses another package.
message Uses {
  // The other.%s
  acme.other.v1.Other other = 1;
}
`

func body(comment string) string { return strings.Replace(uses, "%s", comment, 1) }

func TestLintLevels(t *testing.T) {
	const off = "\n  // (-- api-linter: core::0215::foreign-type-reference=disabled\n  //     aip.dev/not-precedent: It is theirs. --)"
	for _, tc := range []struct {
		name, body, config string
		deny               []string
		want               string // severity and code of each problem
		fails              bool
	}{
		{"reported", body(""), "", nil, "warning " + apilinter.Exempt, false},
		{"a comment may disable the exempt rule", body(off), "", nil, "", false},
		{"allowed with a reason", body(""), "lint:\n  core::0215::foreign-type-reference: {level: allow, reason: theirs}\n", nil, "", false},
		{"allowed without one", body(""), "lint:\n  core::0215::foreign-type-reference: allow\n", nil, "error kiln::lint::no-reason", true},
		{"denied in the configuration", body(""), "lint: {core: deny}\n", nil, "error " + apilinter.Exempt, false},
		{"denied by flag", body(""), "", []string{"core::0215"}, "error " + apilinter.Exempt, false},
		{"another rule", body(""), "lint: {core::0192: {level: allow, reason: no}}\n", nil, "error kiln::lint::cannot-allow", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, c := load(t, tc.body, tc.config)
			if err := Lint(res, tc.deny, c); (err != nil) != tc.fails {
				t.Errorf("error is %v", err)
			}
			var got []string
			for _, d := range c.All() {
				got = append(got, d.Severity.String()+" "+d.Code)
			}
			if s := strings.Join(got, ", "); s != tc.want {
				t.Errorf("got %q", s)
			}
		})
	}
}

// TestDisabledByComment checks that a comment does not switch off a rule
// other than the exempt one, and that the reader is told.
func TestDisabledByComment(t *testing.T) {
	res, c := load(t, "// (-- api-linter: core::0192::has-comments=disabled --)\nmessage Uses { acme.other.v1.Other other = 1; }\n",
		"lint: {core::0215::foreign-type-reference: {level: allow, reason: theirs}}\n")
	if err := Lint(res, nil, c); err != nil {
		t.Fatal(err)
	}
	told := 0
	for _, d := range c.All() {
		if d.Code == "core::0192::has-comments" && len(d.Notes) == 1 && strings.Contains(d.Notes[0], "no effect") {
			told++
		}
	}
	if told == 0 {
		t.Errorf("got %v", c.All())
	}
}

// TestRedundantAnnotation uses a key whose annotation, deprecated, a rule can
// derive. No standard key has both yet.
func TestRedundantAnnotation(t *testing.T) {
	res, c := load(t, `
// Uses another package.
message Uses {
  // (-- api-linter: core::0215::foreign-type-reference=disabled --)
  // The other.
  acme.other.v1.Other other = 1;
  // Deprecated: it is old.
  string old_name = 2 [deprecated = true];
  // Deprecated: use other.
  string name_two = 3 [deprecated = true];
}
`, "")
	old := &fact.Key[bool]{
		ID: "test.old", Kind: ir.KindField,
		Annotation: func(m *ir.Module, r ir.Ref) (bool, source.Span, bool) {
			for _, o := range m.Node(r).Options {
				if o.Name == "deprecated" {
					return true, o.Span, true
				}
			}
			return false, source.Span{}, false
		},
		Rules: []fact.Rule[bool]{{ID: "test/old", Derive: func(q *fact.Query, r ir.Ref) (bool, bool) {
			return strings.HasPrefix(q.Module().Node(r).Short(), "old_"), true
		}}},
	}
	res.Facts.Register(old)
	if err := Lint(res, nil, c); err != nil {
		t.Fatal(err)
	}
	all := c.All()
	if len(all) != 1 || all[0].Code != rules.CodeRedundantAnnotation || len(all[0].Suggestions) != 1 {
		t.Fatalf("got %v", all)
	}
	f := res.Sources.Get("in.proto")
	if got := f.Text(all[0].Suggestions[0].Edits[0].Span); got != " [deprecated = true]" || f.Line(all[0].Span.Start.Line) != "  string old_name = 2 [deprecated = true];" {
		t.Errorf("deletes %q at %s", got, all[0].Span)
	}
}
