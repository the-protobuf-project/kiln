package build

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// TestUnverified checks that features.utf8_validation is resolved for each
// field: from the field, or else the file, or else the syntax.
func TestUnverified(t *testing.T) {
	m := load(t, "utf8", "feat.proto", "two.proto", "three.proto")
	for name, want := range map[string]bool{
		"feat.M.inherited":    true,
		"feat.M.verified":     false,
		"feat.M.raw":          false,
		"feat.M.counts":       true,
		"feat.M.numbers":      false,
		"feat.M.checked":      false,
		"feat.M.loose":        true,
		"feat.M.Inner.name":   false,
		"feat.M.Inner.tags":   true,
		"feat.M.Inner.labels": false,
		"two.M.name":          true,
		"two.M.size":          false,
		"two.M.labels":        true,
		"three.M.name":        false,
		"three.M.labels":      false,
	} {
		r, ok := m.Lookup(name)
		if !ok || r.Kind != ir.KindField {
			t.Fatalf("%s is %+v", name, r)
		}
		if got := m.Fields[r.Index].Unverified; got != want {
			t.Errorf("%s: unverified = %v, want %v", name, got, want)
		}
	}
}
