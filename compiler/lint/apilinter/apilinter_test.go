package apilinter

import (
	"strings"
	"testing"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/lint"
)

func TestRules(t *testing.T) {
	var lowerable, off []string
	codes := map[string]bool{}
	for _, r := range Rules() {
		if codes[r.Code] || r.About == "" || !strings.HasPrefix(r.URL, "https://linter.aip.dev/") {
			t.Errorf("rule %+v", r)
		}
		codes[r.Code] = true
		if r.Lowerable {
			lowerable = append(lowerable, r.Code)
		}
		if r.Default == lint.Allow {
			off = append(off, r.Code)
		}
	}
	if len(codes) < 300 {
		t.Errorf("only %d rules", len(codes))
	}
	if len(lowerable) != 1 || lowerable[0] != Exempt {
		t.Errorf("rules that may be allowed: %v", lowerable)
	}
	for _, code := range off {
		if !strings.HasPrefix(code, "cloud::") {
			t.Errorf("%s is off", code)
		}
	}
	// A rule that the linter renames would lose its fix in silence.
	for code := range fixes {
		if !codes[code] {
			t.Errorf("there is a fix for %s, which is not a rule", code)
		}
	}
}

// TestRuleFails checks that a rule that panics is reported and not fatal.
func TestRuleFails(t *testing.T) {
	rule := &upstream.FileRule{Name: "core::0000::boom", LintFile: func(protoreflect.FileDescriptor) []upstream.Problem { panic("boom") }}
	var c diag.Collector
	lint.Run([]lint.Rule{{Code: "core::0000::boom", Default: lint.Deny, Check: func(p *lint.Pass) { check(p, rule.Name, rule) }}},
		nil, lint.Pass{Files: []protoreflect.FileDescriptor{timestamppb.File_google_protobuf_timestamp_proto}}, &c)
	all := c.All()
	if len(all) != 1 || all[0].Code != CodeRule || !strings.Contains(all[0].Message, "boom") {
		t.Errorf("got %v", all)
	}
}

func TestQuoted(t *testing.T) {
	for in, want := range map[string]string{
		`set "Name".`: "Name", `no quotes`: "", `an "open one`: "", `"a" and "b"`: "b",
	} {
		if got := quoted(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}
