package config

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

func TestBuiltins(t *testing.T) {
	for text, want := range map[string]bool{"": false, "builtins:\n  comments: true\n": true, "builtins:\n  comments: false\n": false, "builtins: {}\n": false} {
		var c diag.Collector
		cfg, ok := Parse("kiln.yaml", []byte(text), nil, &c)
		if !ok || cfg.Builtins.Comments != want {
			t.Errorf("%q: comments = %v, ok = %v, %v", text, cfg.Builtins.Comments, ok, c.All())
		}
	}
}

func TestBuiltinsErrors(t *testing.T) {
	for text, want := range map[string]string{
		"builtins:\n  comments: maybe\n": "comments must be true or false",
		"builtins: true\n":               "builtins must be a mapping",
		"builtins:\n  other: true\n":     "builtins has no setting \"other\"",
	} {
		var c diag.Collector
		if _, ok := Parse("kiln.yaml", []byte(text), nil, &c); ok {
			t.Errorf("%q parsed", text)
			continue
		}
		if all := c.All(); len(all) != 1 || !strings.Contains(all[0].Message, want) {
			t.Errorf("%q: %v, want %q", text, all, want)
		}
	}
}
