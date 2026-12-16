package aip

import (
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// option returns the first option of the node at r with the given name.
func option(m *ir.Module, r ir.Ref, name string) (ir.Option, bool) {
	if n := m.Node(r); n != nil {
		for _, o := range n.Options {
			if o.Name == name {
				return o, true
			}
		}
	}
	return ir.Option{}, false
}

// Sensitive says the value of a field must not be shown or recorded: it is
// marked debug_redact. Generated code leaves it out of logs and traces.
var Sensitive = &fact.Key[bool]{
	ID: "aip.sensitive", Kind: ir.KindField,
	Annotation: func(m *ir.Module, r ir.Ref) (bool, source.Span, bool) {
		o, ok := option(m, r, "debug_redact")
		if !ok {
			return false, source.Span{}, false
		}
		v, n := protowire.ConsumeVarint(o.Raw)
		return v != 0, o.Span, n > 0
	},
}

// HoldsSensitive says a message has a Sensitive field, or a field whose
// message does, at any depth. Such a message cannot be recorded whole. A
// message that contains itself is followed until the answer stops changing.
var HoldsSensitive = &fact.Key[bool]{
	ID: "aip.holds_sensitive", Kind: ir.KindMessage,
	Join: func(a, b bool) bool { return a || b },
}

// The rule asks for HoldsSensitive itself, which Go does not allow in the
// declaration of HoldsSensitive.
func init() {
	HoldsSensitive.Rules = rule("aip/holds-sensitive-from-fields", holdsSensitive)
}

// holdsSensitive derives HoldsSensitive for the message at r.
func holdsSensitive(q *fact.Query, r ir.Ref) (bool, bool) {
	msg := message(q, r)
	if msg == nil {
		return false, false
	}
	holds := false
	fields(q, msg, func(at ir.Ref, f *ir.Field) {
		switch {
		case holds:
		case fact.Get(q, Sensitive, at).V:
			holds = true
		case f.Type.Ref.Kind == ir.KindMessage:
			holds = fact.Get(q, HoldsSensitive, f.Type.Ref).V
		}
	})
	return holds, true
}
