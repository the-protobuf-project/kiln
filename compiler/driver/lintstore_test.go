package driver

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/lint"
	"github.com/the-protobuf-project/kiln/compiler/lint/apilinter"
	lintstore "github.com/the-protobuf-project/kiln/compiler/lint/store"
)

// tree is a small API in a temporary directory, linted with a store.
type tree struct {
	t     *testing.T
	dir   string
	cache string
	opts  Options
	rules []lint.Rule
}

// newTree writes in.proto, which imports deps/other.proto, and a kiln.yaml.
func newTree(t *testing.T) *tree {
	t.Helper()
	tr := &tree{t: t, dir: t.TempDir(), cache: t.TempDir(), rules: LintRules()}
	tr.write("deps/other.proto", other)
	tr.write("src/in.proto", "syntax = \"proto3\";\npackage acme.lint.v1;\nimport \"other.proto\";\n"+java+body(""))
	tr.write("src/two.proto", "syntax = \"proto3\";\npackage acme.lint.v2;\n"+java+"message Two {}\n")
	tr.write("kiln.yaml", "")
	tr.opts = Options{
		Inputs:      []string{filepath.Join(tr.dir, "src/in.proto")},
		ImportPaths: []string{filepath.Join(tr.dir, "src"), filepath.Join(tr.dir, "deps")},
		Config:      filepath.Join(tr.dir, "kiln.yaml"),
	}
	return tr
}

// write sets the text of the file at name.
func (tr *tree) write(name, text string) {
	tr.t.Helper()
	path := filepath.Join(tr.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tr.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		tr.t.Fatal(err)
	}
}

// entries returns how many results the store holds.
func (tr *tree) entries() int {
	found, _ := filepath.Glob(filepath.Join(tr.cache, "*.lint"))
	return len(found)
}

// lint loads and lints the tree with the store, and returns what was
// reported, in order, and whether a result was added to the store.
func (tr *tree) lint(deny ...string) (reported []diag.Diagnostic, added bool) {
	tr.t.Helper()
	before := tr.entries()
	var c diag.Collector
	res, err := Load(context.Background(), tr.opts, &c)
	if err != nil {
		tr.t.Fatalf("%v: %v", err, c.All())
	}
	if err := lintStored(tr.rules, res, tr.opts, deny, &c, lintstore.Open(tr.cache)); err != nil {
		tr.t.Fatal(err)
	}
	return c.All(), tr.entries() > before
}

func TestStoreReplays(t *testing.T) {
	tr := newTree(t)
	cold, added := tr.lint()
	if !added || len(cold) == 0 {
		t.Fatalf("a first run keeps %v what it found: %d", added, len(cold))
	}
	warm, added := tr.lint()
	if added || !reflect.DeepEqual(cold, warm) {
		t.Errorf("a second run adds %v and reports %v, not %v", added, warm, cold)
	}
}

func TestStoreKey(t *testing.T) {
	tr := newTree(t)
	tr.lint()
	for _, tc := range []struct {
		name  string
		deny  []string
		apply func()
	}{
		{"a file", nil, func() {
			tr.write("src/in.proto", "syntax = \"proto3\";\npackage acme.lint.v1;\nimport \"other.proto\";\n"+java+body("")+"\nmessage More {}\n")
		}},
		{"an import", nil, func() { tr.write("deps/other.proto", other+"// A comment.\nmessage Added {}\n") }},
		{"a rule level", []string{"core::0215"}, func() {}},
		{"kiln.yaml", nil, func() { tr.write("kiln.yaml", "lint: {core: deny}\n") }},
		{"the edition", nil, func() { tr.opts.Edition = 2023 }},
		{"the roots", nil, func() { tr.opts.Inputs = append(tr.opts.Inputs, filepath.Join(tr.dir, "src/two.proto")) }},
		{"the built-in comments", nil, func() { on := true; tr.opts.BuiltinComments = &on }},
		{"kiln.yaml builtins on", nil, func() {
			tr.opts.BuiltinComments = nil
			tr.write("kiln.yaml", "lint: {core: deny}\nbuiltins: {comments: true}\n")
		}},
		{"the flag against kiln.yaml", nil, func() { off := false; tr.opts.BuiltinComments = &off }},
		{"the import paths", nil, func() { tr.opts.ImportPaths = []string{tr.opts.ImportPaths[1], tr.opts.ImportPaths[0]} }},
	} {
		tc.apply()
		if _, added := tr.lint(tc.deny...); !added {
			t.Errorf("a change of %s does not miss", tc.name)
		}
		if _, added := tr.lint(tc.deny...); added {
			t.Errorf("after a change of %s, the same run misses again", tc.name)
		}
	}
}

func TestStoreDeniedLevels(t *testing.T) {
	tr := newTree(t)
	warned, _ := tr.lint()
	denied, _ := tr.lint("core::0215")
	again, added := tr.lint("core::0215")
	if added || !reflect.DeepEqual(denied, again) || reflect.DeepEqual(warned, denied) {
		t.Errorf("warned %v, denied %v, again %v (added %v)", warned, denied, again, added)
	}
	for _, d := range again {
		if d.Code == apilinter.Exempt && d.Severity != diag.Error {
			t.Errorf("a replay lost the level of %s: %v", d.Code, d.Severity)
		}
	}
}

func TestStoreSkipsFailedRule(t *testing.T) {
	tr := newTree(t)
	tr.rules = append([]lint.Rule{{Code: "test::0001::boom", Default: lint.Warn, Check: func(p *lint.Pass) {
		p.Report(diag.New(apilinter.CodeRule, diag.Error, p.Module.Files[p.Roots[0]].Span, "the rule failed"))
	}}}, tr.rules...)
	if got, added := tr.lint(); added || len(got) == 0 {
		t.Errorf("a run with a failed rule is kept: %v, %d reported", added, len(got))
	}
	if tr.entries() != 0 {
		t.Error("the store holds a failed run")
	}
}

// TestStoreSkipsPanic checks that a rule that panics leaves no entry.
func TestStoreSkipsPanic(t *testing.T) {
	tr := newTree(t)
	tr.rules = append([]lint.Rule{{Code: "test::0002::panic", Default: lint.Warn, Check: func(*lint.Pass) {
		panic("a rule broke")
	}}}, tr.rules...)
	func() {
		defer func() { recover() }()
		tr.lint()
	}()
	if tr.entries() != 0 {
		t.Error("the store holds a run that panicked")
	}
}

func TestStoreIgnoresSettingsErrors(t *testing.T) {
	tr := newTree(t)
	tr.lint()
	var c diag.Collector
	res, _ := Load(context.Background(), tr.opts, &c)
	for range 2 {
		if err := lintStored(tr.rules, res, tr.opts, []string{"core::nope"}, &c, lintstore.Open(tr.cache)); err != ErrFailed {
			t.Fatalf("a rule that does not exist: %v", err)
		}
	}
	if tr.entries() != 1 {
		t.Errorf("a run that cannot start is kept: %d entries", tr.entries())
	}
}
