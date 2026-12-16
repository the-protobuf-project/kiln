package compat

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// TestCodes checks that every code of the package can be accepted.
func TestCodes(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`= "(kiln::breaking::.+)"`).FindAllStringSubmatch(string(data), -1) {
			want = append(want, m[1])
		}
	}
	got := slices.Sorted(slices.Values(codes))
	if slices.Sort(want); !slices.Equal(got, want) {
		t.Errorf("codes lists %q, the constants are %q", got, want)
	}
}

func TestCheck(t *testing.T) {
	var c diag.Collector
	Check([]Accept{{Break: "renamed"}, {Break: "kiln::breaking::removed"}}, &c)
	if len(c.All()) != 0 {
		t.Errorf("known codes: %v", c.All())
	}
	at := source.Span{File: "kiln.yaml", Start: source.Pos{Line: 3, Col: 14}}
	for _, name := range []string{"renmed", "kiln::breaking", "breaking::renamed", "core::0131", "kiln::breaking::kiln::breaking::renamed"} {
		var c diag.Collector
		Check([]Accept{{Break: name, BreakSpan: at}}, &c)
		all := c.All()
		if len(all) != 1 || all[0].Code != CodeUnknownBreak || all[0].Severity != diag.Error || all[0].Span != at || !strings.Contains(all[0].Help, "renamed, renumbered") {
			t.Errorf("%s: %v", name, all)
		}
	}
}
