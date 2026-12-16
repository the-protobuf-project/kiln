package fact

// pending is an answer that rests on an entry that is still being computed:
// on what a read of that entry was given while it ran. Without keeping it,
// every way through a group of messages that hold each other would be walked
// again, which for a dense group never ends.
type pending struct {
	e   entry
	res *result
	// low is the depth of the lowest running entry it rests on.
	low int
}

// reuse returns the pending answer to e.
func (t *Table) reuse(e entry) (*result, bool) {
	p := t.tentative[e]
	if p == nil || len(t.stack) == 0 {
		return nil, false
	}
	top := t.stack[len(t.stack)-1]
	top.low = min(top.low, p.low)
	return p.res, true
}

// start returns what a read of e is given while e runs. An answer that was
// dropped since a value it rests on grew is where e starts again: a Join only
// makes values grow, so the answer can only be that or more. Without it, each
// time would start from the bottom and grow the same way again.
func (t *Table) start(s *spec, e entry) any {
	if v, ok := t.hint[e]; ok && s.join != nil && s.holds(v) {
		return v
	}
	return s.bottom
}

// drop forgets the pending answers made since mark. They may rest on a value
// that has changed.
func (t *Table) drop(mark int) {
	for _, p := range t.pending[mark:] {
		if t.tentative[p.e] == p {
			delete(t.tentative, p.e)
			t.hint[p.e] = p.res.value
		}
	}
	t.pending = t.pending[:mark]
}

// settle decides about res, which f has just computed, and about the answers
// computed while it ran. When res rests on nothing below it, they are final.
// Otherwise they now rest on what res rests on.
func (t *Table) settle(s *spec, res *result, f *frame) {
	seen := s.def // what a read of res was given while it ran
	if s.join != nil {
		seen = res.provisional
	}
	if res.selfRead && (res.value == nil || seen == nil || !s.equal(res.value, seen)) {
		t.drop(f.mark)
	}
	final := f.low >= res.depth
	kept := t.pending[:f.mark]
	for _, p := range t.pending[f.mark:] {
		switch {
		case t.tentative[p.e] != p: // computed again since
		case p.low < res.depth:
			kept = append(kept, p)
		case final:
			delete(t.tentative, p.e)
			t.results[p.e] = p.res
		default:
			p.low = f.low
			kept = append(kept, p)
		}
	}
	t.pending = kept
	switch {
	case !final:
		delete(t.results, f.e)
		p := &pending{e: f.e, res: res, low: f.low}
		t.tentative[f.e], t.pending = p, append(t.pending, p)
		parent := t.stack[len(t.stack)-1]
		parent.low = min(parent.low, f.low)
	case len(t.stack) == 0:
		clear(t.hint)
	}
}
