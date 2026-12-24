package build

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// TestJSONFormat checks that features.json_format is resolved: for a file
// from what it says or else its syntax, and for a message or an enum only
// when what holds there is not what its file has.
func TestJSONFormat(t *testing.T) {
	m := load(t, "jsonformat", "ed.proto", "plain.proto", "two.proto", "three.proto")
	files := map[string]string{}
	for i := range m.Files {
		files[m.Files[i].Name] = m.Files[i].JSONFormat
	}
	for name, want := range map[string]string{
		"ed.proto": "legacy_best_effort", "plain.proto": "allow",
		"two.proto": "legacy_best_effort", "three.proto": "legacy_best_effort",
	} {
		if files[name] != want {
			t.Errorf("%s: json_format = %q, want %q (files: %v)", name, files[name], want, files)
		}
	}
	for name, want := range map[string]string{
		"jf.v1.A":        "", // as the file
		"jf.v1.A.Inside": "",
		"jf.v1.B":        "allow",
		"jf.v1.B.Nested": "allow", // from the message around it
		"jf.v1.B.Kind":   "allow",
		"jf.v1.B.Legacy": "", // says what the file says
		"jf.v1.Top":      "allow",
		"jf.v1.Plain":    "",
		"jf.v1.Two":      "",
		"jf.v1.Three":    "",
	} {
		r, ok := m.Lookup(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		got := ""
		switch r.Kind {
		case ir.KindMessage:
			got = m.Messages[r.Index].JSONFormat
		case ir.KindEnum:
			got = m.Enums[r.Index].JSONFormat
		}
		if got != want {
			t.Errorf("%s: json_format = %q, want %q", name, got, want)
		}
	}
}
