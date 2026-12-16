package fact

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

func TestRedundant(t *testing.T) {
	table, m, _ := load(t, 0)
	table.Register(readOnly)
	got := table.Redundant()
	if len(got) != 1 || got[0].Ref != ref(t, m, "lib.Library.GetBook") {
		t.Errorf("got %+v", got)
	}
}

// TestOverrides checks which lines of configuration change nothing. A line
// that sets several nodes does so only if none of them changes.
func TestOverrides(t *testing.T) {
	table, m, _ := load(t, 0)
	table.Register(readOnly)
	get, del, list := ref(t, m, "lib.Library.GetBook"), ref(t, m, "lib.Library.DeleteBook"), ref(t, m, "lib.Library.ListBooks")
	line := func(n int) source.Span {
		return source.Span{File: "kiln.yaml", Start: source.Pos{Line: n, Col: 1, Offset: n}}
	}
	table.Override(readOnly.ID, list, true, line(1)) // derived
	table.Override(readOnly.ID, get, true, line(2))  // the same for one
	table.Override(readOnly.ID, del, false, line(2)) // and not for the other
	got := table.Overrides()
	if len(got) != 2 || got[0].Span.Start.Line != 1 || !got[0].Idle || got[1].Idle {
		t.Errorf("got %+v", got)
	}
	// Asking must not change the answers.
	if v := Get(table.Query(), readOnly, del); v.V || v.Source != Overlay {
		t.Errorf("after asking, the overlay gives %+v", v)
	}
}
