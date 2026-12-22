package driver

import (
	"context"
	"regexp"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// docLine matches a line of the IR text that holds a comment.
var docLine = regexp.MustCompile(`(?m)^[ \t]*doc ".*"\n`)

// TestBuiltinCommentsOnlyAddComments checks that the comments of built-in
// files are all that the opt-in adds: the IR is the same once they are left
// out, the files of the build are the same, and so is what lint reports.
func TestBuiltinCommentsOnlyAddComments(t *testing.T) {
	yes, no := true, false
	var texts [2]string
	var lints [2][]diag.Diagnostic
	for _, dir := range []string{"../../cmd/kiln/testdata/library", "../../cmd/kiln/testdata/messy"} {
		compareBuiltinComments(t, dir, &no, &yes, &texts, &lints)
	}
}

// compareBuiltinComments loads dir without and with the comments.
func compareBuiltinComments(t *testing.T, dir string, no, yes *bool, texts *[2]string, lints *[2][]diag.Diagnostic) {
	for i, on := range []*bool{no, yes} {
		var found diag.Collector
		res, err := Load(context.Background(), Options{Inputs: []string{dir}, ImportPaths: []string{dir}, BuiltinComments: on}, &found)
		if err != nil {
			t.Fatalf("builtin comments %v: %v, %v", *on, err, found.All())
		}
		if err := Lint(res, nil, &found); err != nil {
			t.Fatal(err)
		}
		texts[i], lints[i] = text.Print(res.Module), found.All()
	}
	if len(texts[0]) == 0 {
		t.Fatalf("%s: nothing to compare", dir)
	}
	if texts[0] == texts[1] {
		t.Errorf("%s: the IR with the comments of built-in files has none more", dir)
	}
	if got := docLine.ReplaceAllString(texts[1], ""); got != docLine.ReplaceAllString(texts[0], "") {
		t.Errorf("%s: the IR differs by more than comments", dir)
	}
	if len(lints[0]) != len(lints[1]) {
		t.Fatalf("%s: diagnostics: %d without, %d with", dir, len(lints[0]), len(lints[1]))
	}
	for i := range lints[0] {
		if lints[0][i].Code != lints[1][i].Code || lints[0][i].Message != lints[1][i].Message || lints[0][i].Span != lints[1][i].Span {
			t.Errorf("%s: diagnostic %d differs: %v and %v", dir, i, lints[0][i], lints[1][i])
		}
	}
}

// TestBuiltinCommentsFromConfig checks that the key of the configuration is
// read, and that the option wins over it.
func TestBuiltinCommentsFromConfig(t *testing.T) {
	dir := "../../cmd/kiln/testdata/library"
	cfg := map[string][]byte{"kiln.yaml": []byte("builtins:\n  comments: true\n")}
	no := false
	base, err := Load(context.Background(), Options{Inputs: []string{dir}, ImportPaths: []string{dir}, BuiltinComments: &no}, diag.Discard)
	if err != nil {
		t.Fatal(err)
	}
	plain := len(docLine.FindAllString(text.Print(base.Module), -1))
	for _, c := range []struct {
		on   *bool
		want bool
	}{{nil, true}, {&no, false}} {
		res, err := Load(context.Background(), Options{Inputs: []string{dir}, ImportPaths: []string{dir}, Config: "kiln.yaml", Replace: cfg, BuiltinComments: c.on}, diag.Discard)
		if err != nil {
			t.Fatal(err)
		}
		got := len(docLine.FindAllString(text.Print(res.Module), -1))
		if more := got > plain; more != c.want {
			t.Errorf("option %v: %d comments against %d without, want more: %v", c.on, got, plain, c.want)
		}
	}
}
