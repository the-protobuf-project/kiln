package fact

import (
	"math"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// maxRounds bounds the repetition of a looping derivation whose Join does
// not settle.
const maxRounds = 64

// result is the answer to one entry, and its state while being computed.
type result struct {
	value     any
	source    Source
	rule      string
	span      source.Span
	redundant bool
	reads     []Read

	running     bool // on the stack now
	depth       int  // its index in the stack while running
	selfRead    bool // something read it while it was running
	provisional any  // what such a read is given
	reported    bool // CodeCycle has been reported for it
}

// frame is one entry being computed.
type frame struct {
	e     entry
	reads []Read
	// low is the smallest stack depth of a running entry that this one
	// read, directly or through others. Below its own depth, the answer
	// rests on a value that is still changing and must not be cached.
	low int
}

// resolve answers s for the node at r, from the cache when it can.
func (t *Table) resolve(s *spec, r ir.Ref) *result {
	e := entry{s.id, r}
	if len(t.stack) > 0 {
		top := t.stack[len(t.stack)-1]
		top.reads = append(top.reads, Read{s.id, r})
	}
	if res := t.results[e]; res != nil {
		if res.running {
			return t.loop(s, res)
		}
		return res
	}
	if s.kind != ir.KindInvalid && r.Kind != s.kind {
		t.out.Report(diag.New(CodeKind, diag.Error, t.at(r), "fact %s applies to a %s, but %s is a %s", s.id, s.kind, t.name(r), r.Kind))
		return &result{value: s.def, source: Default}
	}
	res := &result{running: true, depth: len(t.stack), provisional: s.bottom}
	f := &frame{e: e, low: math.MaxInt}
	t.results[e] = res
	t.stack = append(t.stack, f)
	t.answer(s, r, res, f)
	t.stack = t.stack[:len(t.stack)-1]
	res.running, res.reads = false, f.reads
	if f.low < res.depth {
		// The answer used a value that an entry further down is still
		// settling. Hand it back but compute it again next time.
		delete(t.results, e)
		parent := t.stack[len(t.stack)-1]
		parent.low = min(parent.low, f.low)
	}
	return res
}

// answer runs the four steps for one entry and fills res.
func (t *Table) answer(s *spec, r ir.Ref, res *result, f *frame) {
	if o, ok := t.overlays[entry{s.id, r}]; ok {
		if s.holds(o.value) {
			res.value, res.source, res.span = o.value, Overlay, o.span
			return
		}
		t.out.Report(diag.New(CodeType, diag.Error, o.span, "overlay sets %s to a %T, which is not its type", s.id, o.value))
	}
	if s.annotate != nil {
		if v, span, ok := s.annotate(t.m, r); ok {
			res.value, res.source, res.span = v, Annotation, span
			if derived, _, ok := t.derive(s, r, res, f); ok {
				res.redundant = s.equal(v, derived)
			}
			return
		}
	}
	if v, rule, ok := t.derive(s, r, res, f); ok {
		res.value, res.source, res.rule = v, Derived, rule
		return
	}
	if !s.required {
		res.value, res.source = s.def, Default
		return
	}
	d := diag.New(CodeMissing, diag.Error, t.at(r), "%s is needed for %s and nothing says what it is", s.id, t.name(r))
	if s.help != "" {
		d = d.WithHelp("%s", s.help)
	}
	t.out.Report(d)
}

// derive runs the rule that applies in this table's edition. When the
// derivation read its own entry, it is repeated with the joined value until
// that stops changing.
func (t *Table) derive(s *spec, r ir.Ref, res *result, f *frame) (any, string, bool) {
	rule := t.rule(s)
	if rule == nil {
		return nil, "", false
	}
	for round := 0; ; round++ {
		res.selfRead, f.reads = false, f.reads[:0]
		v, ok := rule.derive(&Query{t}, r)
		if !ok {
			return nil, "", false
		}
		if !res.selfRead || s.join == nil {
			return v, rule.id, true
		}
		next := s.join(res.provisional, v)
		if s.equal(next, res.provisional) || round == maxRounds {
			return next, rule.id, true
		}
		res.provisional = next
	}
}

// rule returns the rule of s with the highest edition this table allows,
// or nil when there is none.
func (t *Table) rule(s *spec) *erasedRule {
	var best *erasedRule
	for i := range s.rules {
		rule := &s.rules[i]
		if t.edition != 0 && rule.edition > t.edition {
			continue
		}
		if best == nil || rule.edition > best.edition {
			best = rule
		}
	}
	return best
}

// loop handles a read of an entry that is still being computed.
func (t *Table) loop(s *spec, res *result) *result {
	top := t.stack[len(t.stack)-1]
	top.low = min(top.low, res.depth)
	res.selfRead = true
	if s.join != nil {
		return &result{value: res.provisional, source: Derived}
	}
	if !res.reported {
		res.reported = true
		var chain []string
		for _, f := range t.stack[res.depth:] {
			chain = append(chain, f.e.id+" of "+t.name(f.e.ref))
		}
		chain = append(chain, chain[0])
		head := t.stack[res.depth].e
		t.out.Report(diag.New(CodeCycle, diag.Error, t.at(head.ref), "fact %s of %s depends on itself", s.id, t.name(head.ref)).
			WithNote("the chain is %s", strings.Join(chain, " -> ")).
			WithHelp("give the key a Join so the loop can be evaluated, or break the chain"))
	}
	return &result{value: s.def, source: Default}
}
