package config

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

func TestAgainst(t *testing.T) {
	var c diag.Collector
	set := source.NewSet()
	cfg, ok := Parse("kiln.yaml", []byte(`against:
  accept:
    - break: renamed
      node: a.v1.Book.title
      reason: >-
        No client
        has read it.
    - {break: kiln::breaking::removed, node: a.com/Book, reason: 2024}
`), set, &c)
	if !ok || len(cfg.Accept) != 2 {
		t.Fatalf("%+v, %v", cfg, c.All())
	}
	a, b := cfg.Accept[0], cfg.Accept[1]
	if a.Break != "renamed" || a.Node != "a.v1.Book.title" || a.Reason != "No client has read it." {
		t.Errorf("got %+v", a)
	}
	if b.Break != "kiln::breaking::removed" || b.Node != "a.com/Book" || b.Reason != "2024" {
		t.Errorf("got %+v", b)
	}
	if f := set.Get("kiln.yaml"); f.Text(a.NodeSpan) != a.Node || f.Text(b.BreakSpan) != b.Break {
		t.Errorf("the spans are %s and %s", a.NodeSpan, b.BreakSpan)
	}
	for _, empty := range []string{"against:\n  accept:\n", "against: {accept: []}\n", "against: {}\n"} {
		if cfg, ok := Parse("kiln.yaml", []byte(empty), nil, &c); !ok || len(cfg.Accept) != 0 {
			t.Errorf("%q: %v", empty, c.All())
		}
	}
}

func TestAgainstErrors(t *testing.T) {
	for _, tc := range []struct{ text, code, at, says string }{
		{"against: [a]\n", CodeBadValue, "1:10", "must be a mapping"},
		{"against:\n  allow: []\n", CodeUnknownKey, "2:3", `no setting "allow"`},
		{"against:\n  accept: renamed\n", CodeBadValue, "2:11", "must be a list"},
		{"against:\n  accept:\n    - renamed\n", CodeBadValue, "3:7", "is a mapping with"},
		{"against:\n  accept:\n    - {break: removed, reason: r}\n", CodeBadValue, "3:7", "needs a node"},
		{"against:\n  accept:\n    - {node: a.B, reason: r}\n", CodeBadValue, "3:7", "needs a break"},
		{"against:\n  accept:\n    - {break: removed, node: a.B}\n", CodeBadValue, "3:7", "needs a reason"},
		{"against:\n  accept:\n    - break: removed\n      node: a.B\n      reason: \"  \"\n", CodeBadValue, "5:15", "not blank"},
		{"against:\n  accept:\n    - break: removed\n      node: a.B\n      reason: ~\n", CodeBadValue, "5:15", "not blank"},
		{"against:\n  accept:\n    - break: removed\n      node: a.B\n      reason:\n", CodeBadValue, "5:14", "not blank"},
		{"against:\n  accept:\n    - break: removed\n      node: [a.B]\n      reason: r\n", CodeBadValue, "4:13", "must be text"},
		{"against:\n  accept:\n    - break: removed\n      node: a.*\n      reason: r\n", CodeBadValue, "4:13", "one full name"},
		{"against:\n  accept:\n    - break: removed\n      break: renamed\n      node: a.B\n      reason: r\n", CodeBadValue, "4:14", "set twice"},
		{"against:\n  accept: []\n  accept: []\n", CodeBadValue, "3:11", "accept is set twice"},
		{"against: {}\nagainst: {}\n", CodeBadValue, "2:10", "against is set twice"},
		{"against:\n  accept:\n    - break: removed\n      node: a.B\n      why: r\n", CodeUnknownKey, "5:7", `no setting "why"`},
	} {
		var c diag.Collector
		if _, ok := Parse("kiln.yaml", []byte(tc.text), nil, &c); ok {
			t.Errorf("accepted:\n%s", tc.text)
			continue
		}
		found := false
		for _, d := range c.All() {
			found = found || d.Code == tc.code && d.Span.String() == "kiln.yaml:"+tc.at && strings.Contains(d.Message, tc.says)
		}
		if !found {
			t.Errorf("want %q at %s, got %v for:\n%s", tc.says, tc.at, c.All(), tc.text)
		}
	}
}

// TestAcceptDeleter deletes entry 0 of each text.
func TestAcceptDeleter(t *testing.T) {
	const a, b = "    - break: removed\n      node: a.A\n      reason: r\n", "    - break: renamed\n      node: a.B\n      reason: r\n"
	const head = "# Top.\nagainst:\n  accept:\n"
	for _, tc := range []struct {
		name, in, want string
		sure           diag.Applicability
	}{
		{"first", head + a + b + "lint: {}\n", head + b + "lint: {}\n", diag.MachineApplicable},
		{"only", head + a + "lint: {}\n", head + "lint: {}\n", diag.MachineApplicable},
		{"no newline at the end", head + strings.TrimSuffix(a, "\n"), head, diag.MachineApplicable},
		{"carriage returns", strings.ReplaceAll(head+a+b, "\n", "\r\n"), strings.ReplaceAll(head+b, "\n", "\r\n"), diag.MachineApplicable},
		{"long text", head + "    - break: removed\n      node: a.A\n      reason: |\n        One.\n\n        # Two.\n\n    # The next.\n" + b, head + "\n    # The next.\n" + b, diag.MachineApplicable},
		{"in line with its key", "against:\n  accept:\n  - break: removed\n    node: a.A\n    reason: r\n  - break: renamed\n    node: a.B\n    reason: r\n",
			"against:\n  accept:\n  - break: renamed\n    node: a.B\n    reason: r\n", diag.MachineApplicable},
		{"braces", head + "    - {break: removed,\n       node: a.A, reason: r}\n" + b, head + b, diag.MachineApplicable},
		{"a comment above", head + "    # As agreed.\n" + a + b, head + "    # As agreed.\n" + b, diag.MaybeIncorrect},
		{"brackets", "against: {accept: [{break: removed, node: a.A, reason: r}]}\n", "", 0},
		{"braces that go on further left", head + "    - {break: removed,\n  node: a.A, reason: r}\n" + b, "", 0},
		{"text that goes on further left", head + "    - break: removed\n      node: a.A\n      reason: \"r\n  s\"\n" + b, "", 0},
		{"a name used elsewhere", head + "    - break: removed\n      node: &n a.A\n      reason: r\nlint: {a: *n}\n", "", 0},
	} {
		f := source.NewFile("kiln.yaml", []byte(tc.in))
		s, ok := AcceptDeleter(f)(0)
		if ok != (tc.want != "") {
			t.Errorf("%s: ok is %v", tc.name, ok)
			continue
		}
		if !ok {
			continue
		}
		e := s.Edits[0].Span
		if got := tc.in[:e.Start.Offset] + tc.in[e.End.Offset:]; got != tc.want || s.Applicability != tc.sure {
			t.Errorf("%s: %s leaves:\n%s", tc.name, s.Applicability, got)
		}
	}
}
