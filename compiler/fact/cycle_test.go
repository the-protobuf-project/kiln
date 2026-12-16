package fact

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// fieldSensitive is true for a field marked debug_redact.
var fieldSensitive = &Key[bool]{
	ID: "test.field_sensitive", Kind: ir.KindField,
	Rules: []Rule[bool]{{ID: "test/redact", Derive: func(q *Query, r ir.Ref) (bool, bool) {
		return option(q.Module(), r, "debug_redact"), true
	}}},
}

// sensitive returns a key that is true for a message holding a sensitive
// field, directly or through the messages its fields point at. Book and
// Author point at each other, so the derivation loops.
func sensitive(join bool) *Key[bool] {
	k := &Key[bool]{ID: "test.sensitive", Kind: ir.KindMessage}
	if join {
		k.Join = func(a, b bool) bool { return a || b }
	}
	k.Rules = []Rule[bool]{{ID: "test/any-field", Derive: func(q *Query, r ir.Ref) (bool, bool) {
		m := q.Module()
		msg := &m.Messages[r.Index]
		found := false
		for i := range int(msg.Fields.Len) {
			at := msg.Fields.At(i)
			if Get(q, fieldSensitive, ir.Ref{Kind: ir.KindField, Index: at}).V {
				found = true
			}
			if f := &m.Fields[at]; f.Type.Scalar == ir.MessageType && Get(q, k, f.Type.Ref).V {
				found = true
			}
		}
		return found, true
	}}}
	return k
}

func TestFixedPoint(t *testing.T) {
	for _, first := range []string{"lib.Author", "lib.Book"} {
		table, m, c := load(t, 0)
		q, key := table.Query(), sensitive(true)
		// Whichever end of the loop is asked first, both ends are sensitive
		// and stay so when asked again from the cache.
		Get(q, key, ref(t, m, first))
		for round := range 2 {
			for name, want := range map[string]bool{"lib.Author": true, "lib.Book": true, "lib.Shelf": false} {
				if v := Get(q, key, ref(t, m, name)); v.V != want || v.Source != Derived {
					t.Errorf("first=%s round %d: %s = %+v, want %v", first, round, name, v, want)
				}
			}
		}
		if all := c.All(); len(all) != 0 {
			t.Errorf("unexpected diagnostics: %v", all)
		}
	}
}

func TestCycleWithoutJoin(t *testing.T) {
	table, m, c := load(t, 0)
	Get(table.Query(), sensitive(false), ref(t, m, "lib.Author"))
	all := c.All()
	if len(all) != 1 || all[0].Code != CodeCycle {
		t.Fatalf("want one %s, got %v", CodeCycle, all)
	}
	chain := "test.sensitive of lib.Author -> test.sensitive of lib.Book -> test.sensitive of lib.Author"
	if len(all[0].Notes) != 1 || !strings.Contains(all[0].Notes[0], chain) {
		t.Errorf("notes = %v", all[0].Notes)
	}
}

func TestExplain(t *testing.T) {
	table, m, _ := load(t, 0)
	key := sensitive(true)
	table.Register(key, fieldSensitive)
	if got := table.Keys(); len(got) != 2 || got[0] != "test.field_sensitive" {
		t.Fatalf("Keys = %v", got)
	}
	shelf := ref(t, m, "lib.Shelf")
	info, ok := table.Explain("test.sensitive", shelf)
	if !ok || info.Value != false || info.Source != Derived || info.Rule != "test/any-field" {
		t.Fatalf("Explain = %+v, %v", info, ok)
	}
	label := ref(t, m, "lib.Shelf.label")
	if len(info.Reads) != 1 || info.Reads[0] != (Read{"test.field_sensitive", label}) {
		t.Errorf("Reads = %v", info.Reads)
	}
	if _, ok := table.Explain("test.unknown", shelf); ok {
		t.Error("Explain answered for a key that is not registered")
	}
}
