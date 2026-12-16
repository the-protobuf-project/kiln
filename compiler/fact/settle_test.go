package fact

import (
	"math/rand/v2"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// TestDenseLoop asks about messages that all hold each other. Walking every
// way through them would never end.
func TestDenseLoop(t *testing.T) {
	const n = 60
	m := &ir.Module{Messages: make([]ir.Message, n)}
	runs := 0
	key := &Key[bool]{ID: "test.holds", Kind: ir.KindMessage, Join: func(a, b bool) bool { return a || b }}
	key.Rules = []Rule[bool]{{ID: "test/any", Derive: func(q *Query, r ir.Ref) (bool, bool) {
		runs++
		holds := r.Index == n/2 // the only one that says so itself
		for i := range uint32(n) {
			holds = Get(q, key, ir.Ref{Kind: ir.KindMessage, Index: i}).V || holds
		}
		return holds, true
	}}}
	q := NewTable(m, nil, 0).Query()
	for i := range uint32(n) {
		if v := Get(q, key, ir.Ref{Kind: ir.KindMessage, Index: i}); !v.V || v.Source != Derived {
			t.Errorf("message %d: %+v", i, v)
		}
	}
	if runs > n*n {
		t.Errorf("%d derivations for %d messages", runs, n)
	}
}

// TestLoopThatDoesNotSettle asks about two messages whose loop has an answer
// that a reader of it did not see: an annotation. The reader must see it when
// it is asked itself.
func TestLoopThatDoesNotSettle(t *testing.T) {
	m := &ir.Module{Messages: make([]ir.Message, 2)}
	at := func(i uint32) ir.Ref { return ir.Ref{Kind: ir.KindMessage, Index: i} }
	key := &Key[bool]{ID: "test.holds", Kind: ir.KindMessage, Join: func(a, b bool) bool { return a || b }}
	key.Rules = []Rule[bool]{{ID: "test/other", Derive: func(q *Query, r ir.Ref) (bool, bool) {
		return Get(q, key, at(1-r.Index)).V, true
	}}}
	table := NewTable(m, nil, 0)
	table.Register(key)
	table.Override(key.ID, at(0), true, m.Messages[0].Span)
	q := table.Query()
	if !Get(q, key, at(0)).V || !Get(q, key, at(1)).V {
		t.Error("the overlay of one message is not what the other holds")
	}
}

// TestLoopsAgreeWithSearch asks, in a random order, which messages of random
// graphs reach a message that says so itself, and checks each answer against
// a plain search of the graph.
func TestLoopsAgreeWithSearch(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for round := range 200 {
		n := 2 + rng.IntN(30)
		edges := make([][]uint32, n)
		for i := range edges {
			for range rng.IntN(4) {
				edges[i] = append(edges[i], uint32(rng.IntN(n)))
			}
		}
		seed := func(i uint32) bool { return i%7 == uint32(round%7) }
		at := func(i uint32) ir.Ref { return ir.Ref{Kind: ir.KindMessage, Index: i} }
		key := &Key[bool]{ID: "test.reaches", Kind: ir.KindMessage, Join: func(a, b bool) bool { return a || b }}
		key.Rules = []Rule[bool]{{ID: "test/edges", Derive: func(q *Query, r ir.Ref) (bool, bool) {
			found := seed(r.Index)
			for _, to := range edges[r.Index] {
				found = Get(q, key, at(to)).V || found
			}
			return found, true
		}}}
		q := NewTable(&ir.Module{Messages: make([]ir.Message, n)}, nil, 0).Query()
		for _, i := range rng.Perm(n) {
			if got, want := Get(q, key, at(uint32(i))).V, reaches(edges, uint32(i), seed); got != want {
				t.Fatalf("round %d: message %d of %v is %v, want %v", round, i, edges, got, want)
			}
		}
	}
}

// reaches reports whether a seed can be reached from the message from.
func reaches(edges [][]uint32, from uint32, seed func(uint32) bool) bool {
	seen := map[uint32]bool{from: true}
	for list := []uint32{from}; len(list) > 0; {
		i := list[0]
		list = list[1:]
		if seed(i) {
			return true
		}
		for _, to := range edges[i] {
			if !seen[to] {
				seen[to] = true
				list = append(list, to)
			}
		}
	}
	return false
}
