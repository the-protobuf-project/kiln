package build

import (
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// option handles a location inside the options of node n, which is node
// idx of its kind. p starts with the number of the option. What follows
// is the index of an element when the option is repeated, and after that
// the fields set inside a message value.
//
// An option can be set whole, in which case it has a location of its own,
// or one field at a time ("option (a).b = 1;"), in which case only its
// fields have locations. Both are covered by giving the option the
// smallest span that holds every location below it.
func (s *spanner) option(n *ir.Node, own owner, idx uint32, p protoreflect.SourcePath, loc *protoreflect.SourceLocation) {
	if len(p) == 0 {
		return // the options as a whole: the brackets of a field
	}
	span := s.span(loc)
	if !span.IsValid() {
		return
	}
	num, rest := p[0], p[1:]
	b := s.b
	switch b.typedAt(own, protowire.Number(num)) {
	case extResource:
		if r := b.m.Messages[idx].Resource; !r.IsZero() {
			grow(&b.m.Resources[r.Index].Span, span)
		}
		return
	case extDefinition:
		if len(rest) > 0 && rest[0] >= 0 && int(rest[0]) < len(b.defAt) && b.defAt[rest[0]] != none {
			grow(&b.m.Resources[b.defAt[rest[0]]].Span, span)
		}
		return
	case -1:
	default:
		return // typed, with no span of its own in the IR
	}
	first, count := 0, 0
	for i := range n.Options {
		if n.Options[i].Number == num {
			if count == 0 {
				first = i
			}
			count++
		}
	}
	// A field number is never zero, so a zero after the option number is
	// an element index. So is anything after an option with two elements.
	switch {
	case count == 0:
	case len(rest) > 0 && (count > 1 || rest[0] == 0):
		if e := int(rest[0]); e >= 0 && e < count {
			grow(&n.Options[first+e].Span, span)
		}
	default:
		for i := first; i < first+count; i++ {
			grow(&n.Options[i].Span, span)
		}
	}
}

// grow widens *into so that it also covers add.
func grow(into *source.Span, add source.Span) {
	if !into.IsValid() {
		*into = add
		return
	}
	if add.Start.Offset < into.Start.Offset {
		into.Start = add.Start
	}
	if add.End.Offset > into.End.Offset {
		into.End = add.End
	}
}
