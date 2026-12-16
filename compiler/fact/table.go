package fact

import (
	"sort"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Diagnostic codes the Table reports.
const (
	// CodeCycle is reported when a derivation depends on itself and its
	// key has no Join to resolve the loop.
	CodeCycle = "kiln::fact-cycle"
	// CodeMissing is reported when nothing answers a required key.
	CodeMissing = "kiln::fact-missing"
	// CodeKind is reported when a key is asked about the wrong kind of node.
	CodeKind = "kiln::fact-kind"
	// CodeType is reported when an overlay sets a value of the wrong type.
	CodeType = "kiln::fact-type"
)

// Table resolves and caches the facts of one module.
type Table struct {
	m       *ir.Module
	out     diag.Sink
	edition int

	keys     map[string]*spec
	overlays map[entry]overlay
	results  map[entry]*result
	stack    []*frame

	// tentative holds the answers that rest on an entry still being
	// computed, and pending the same in the order they were made. hint
	// holds what an answer was before it was dropped.
	tentative map[entry]*pending
	pending   []*pending
	hint      map[entry]any
}

// entry names one fact of one node.
type entry struct {
	id  string
	ref ir.Ref
}

// overlay is a value set from configuration.
type overlay struct {
	value any
	span  source.Span
}

// Read is one fact a derivation asked for.
type Read struct {
	ID  string
	Ref ir.Ref
}

// NewTable returns a Table over m that reports to out. edition selects
// which derivation rules apply; zero means the newest of each key.
func NewTable(m *ir.Module, out diag.Sink, edition int) *Table {
	if out == nil {
		out = diag.Discard
	}
	return &Table{
		m: m, out: out, edition: edition,
		keys: map[string]*spec{}, overlays: map[entry]overlay{}, results: map[entry]*result{},
		tentative: map[entry]*pending{}, hint: map[entry]any{},
	}
}

// Query returns the handle to ask this table for facts with Get.
func (t *Table) Query() *Query { return &Query{t} }

// Register makes keys known by id, so Explain and Override can find them.
// Get does not need a key to be registered.
func (t *Table) Register(keys ...Registered) {
	for _, k := range keys {
		s := k.spec()
		t.keys[s.id] = s
	}
}

// Keys returns the ids of the registered keys, sorted.
func (t *Table) Keys() []string {
	out := make([]string, 0, len(t.keys))
	for id := range t.keys {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Override sets the fact id of the node at r from configuration; span is
// the line that sets it. It wins over every other step. When the same fact
// of the same node was already overridden, the later call wins and Override
// returns the span of the earlier one and true.
//
// Override drops every cached answer, so set overlays before asking.
func (t *Table) Override(id string, r ir.Ref, value any, span source.Span) (source.Span, bool) {
	e := entry{id, r}
	prev, shadowed := t.overlays[e]
	t.overlays[e] = overlay{value, span}
	t.results = map[entry]*result{}
	return prev.span, shadowed
}

// Info is the answer to one fact with everything known about how it was
// reached. It is what "kiln explain fact" prints.
type Info struct {
	ID        string
	Ref       ir.Ref
	Value     any
	Source    Source
	Rule      string
	Span      source.Span
	Redundant bool
	// Reads lists the facts the derivation asked for, in order.
	Reads []Read
}

// Explain answers the registered key id for the node at r. It returns
// false when no key with that id is registered.
func (t *Table) Explain(id string, r ir.Ref) (Info, bool) {
	s, ok := t.keys[id]
	if !ok {
		return Info{}, false
	}
	res := t.resolve(s, r)
	return Info{
		ID: id, Ref: r, Value: res.value, Source: res.source, Rule: res.rule,
		Span: res.span, Redundant: res.redundant, Reads: res.reads,
	}, true
}

// at returns the best span for a diagnostic about the node at r.
func (t *Table) at(r ir.Ref) source.Span {
	n := t.m.Node(r)
	if n == nil {
		return source.Span{}
	}
	if n.NameSpan.IsValid() {
		return n.NameSpan
	}
	return n.Span
}

// name returns the name of the node at r for a message.
func (t *Table) name(r ir.Ref) string {
	if n := t.m.Node(r); n != nil {
		return n.Name
	}
	return "?"
}
