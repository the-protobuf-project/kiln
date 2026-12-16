package lint

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// complain reports one problem as a note, which Run must not keep.
func complain(p *Pass) { p.Report(diag.New("x", diag.Note, source.Span{}, "wrong")) }

var catalogue = []Rule{
	{Code: "core::0131::a", Default: Warn, URL: "https://example.com/a", Check: complain},
	{Code: "core::0131::b", Default: Warn, Lowerable: true, Check: complain},
	{Code: "core::01310::c", Default: Warn, Check: complain},
	{Code: "cloud::1::d", Default: Allow, Check: complain},
}

func TestConfigure(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  []Setting
		want string // a level for each rule, or the code of the problem
	}{
		{"nothing set", nil, "warn warn warn allow"},
		{"one rule", []Setting{{Rule: "core::0131::a", Level: "deny"}}, "deny warn warn allow"},
		{"a group ends at a separator", []Setting{{Rule: "core::0131", Level: "deny"}}, "deny deny warn allow"},
		{"the longest name wins", []Setting{
			{Rule: "core::0131::b", Level: "allow", Reason: "not ours"}, {Rule: "core", Level: "deny"},
		}, "deny allow deny allow"},
		{"the last one wins", []Setting{{Rule: "core", Level: "deny"}, {Rule: "core", Level: "warn"}}, "warn warn warn allow"},
		{"off by default", []Setting{{Rule: "cloud", Level: "warn"}}, "warn warn warn warn"},
		{"has to be followed", []Setting{{Rule: "core::0131::a", Level: "allow", Reason: "no"}}, CodeCannotAllow},
		{"a group with one that has to", []Setting{{Rule: "core::0131", Level: "allow", Reason: "no"}}, CodeCannotAllow},
		{"no reason", []Setting{{Rule: "core::0131::b", Level: "allow", Reason: " "}}, CodeNoReason},
		{"no such rule", []Setting{{Rule: "core::013", Level: "deny"}}, CodeUnknownRule},
		{"no such level", []Setting{{Rule: "core", Level: "forbid"}}, CodeUnknownLevel},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c diag.Collector
			levels, ok := Configure(catalogue, tc.set, &c)
			var got []string
			for _, r := range catalogue {
				got = append(got, levels.Of(r).String())
			}
			if !ok {
				got = []string{c.All()[0].Code}
			}
			if s := strings.Join(got, " "); s != tc.want {
				t.Errorf("got %s", s)
			}
		})
	}
}

func TestRun(t *testing.T) {
	var c diag.Collector
	levels, _ := Configure(catalogue, []Setting{{Rule: "core::0131::b", Level: "deny"}}, &c)
	Run(catalogue, levels, Pass{}, &c)
	all := c.All()
	if len(all) != 3 || all[0].Severity != diag.Warning && all[1].Severity != diag.Warning {
		t.Fatalf("got %v", all)
	}
	errors, links := 0, 0
	for _, d := range all {
		if d.Severity == diag.Error {
			errors++
		}
		if d.URL != "" {
			links++
		}
	}
	if errors != 1 || links != 1 {
		t.Errorf("%d errors and %d links in %v", errors, links, all)
	}
}
