package aip

import (
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// behavior returns the one rule of a key that is true for a field with the
// google.api.field_behavior want.
func behavior(id string, want ir.Behavior) []fact.Rule[bool] {
	return rule(id, func(q *fact.Query, r ir.Ref) (bool, bool) {
		f := field(q, r)
		return f != nil && f.Behavior.Has(want), f != nil
	})
}

// Required says a field must be set by the caller: it is marked REQUIRED
// (AIP-203), or is a required field of proto2, without which a message is not
// valid at all. WireRequired tells the two apart.
var Required = &fact.Key[bool]{
	ID: "aip.required", Kind: ir.KindField,
	Rules: rule("aip/required-from-behavior", func(q *fact.Query, r ir.Ref) (bool, bool) {
		f := field(q, r)
		return f != nil && (f.Behavior.Has(ir.Required) || f.Encoding.Required), f != nil
	}),
}

// WireRequired says the wire format demands a field: it has the label
// "required" of proto2, or features.field_presence = LEGACY_REQUIRED in an
// edition, so a message without it does not parse. A field that is only
// marked REQUIRED (AIP-203) is the API's contract, and is not this: of two
// fields with aip.required, this key says which kind each is.
var WireRequired = &fact.Key[bool]{
	ID: "aip.wire_required", Kind: ir.KindField,
	Rules: rule("aip/wire-required-from-label", func(q *fact.Query, r ir.Ref) (bool, bool) {
		f := field(q, r)
		return f != nil && f.Encoding.Required, f != nil
	}),
}

// OutputOnly says a field is set by the service and ignored on input: it
// is marked OUTPUT_ONLY (AIP-203).
var OutputOnly = &fact.Key[bool]{
	ID: "aip.output_only", Kind: ir.KindField,
	Rules: behavior("aip/output-only-from-behavior", ir.OutputOnly),
}

// Immutable says a field cannot change once its resource exists: it is
// marked IMMUTABLE (AIP-203).
var Immutable = &fact.Key[bool]{
	ID: "aip.immutable", Kind: ir.KindField,
	Rules: behavior("aip/immutable-from-behavior", ir.Immutable),
}

// References is the resource a field holds the name of (AIP-124), as the
// Ref of an ir.Resource. For a google.api.resource_reference with a type,
// it is the resource of that type. For one with a child_type, the field
// holds the name of a parent of that type, so it is the Parent of the
// resource of that type. It is the zero Ref when the field has no
// reference, when the type is "*", and when the resource is not in the
// module.
var References = &fact.Key[ir.Ref]{
	ID: "aip.references", Kind: ir.KindField,
	Rules: rule("aip/references-from-annotation", func(q *fact.Query, r ir.Ref) (ir.Ref, bool) {
		f := field(q, r)
		if f == nil || f.Reference.IsZero() {
			return ir.Ref{}, false
		}
		if f.Reference.Type != "" {
			return q.Module().ResourceFrom(f.Reference.Type, q.Module().PackageOf(r))
		}
		child, ok := q.Module().ResourceFrom(f.Reference.ChildType, q.Module().PackageOf(r))
		if !ok {
			return ir.Ref{}, false
		}
		parent := fact.Get(q, Parent, child).V
		return parent, !parent.IsZero()
	}),
}

// ErrorDomain is the domain a service's errors belong to (AIP-193): its
// google.api.default_host, such as "library.googleapis.com", which is what
// the domain of a google.rpc.ErrorInfo is set to. It is "" for a service
// with no default host.
var ErrorDomain = &fact.Key[string]{
	ID: "aip.error_domain", Kind: ir.KindService,
	Rules: rule("aip/error-domain-from-host", func(q *fact.Query, r ir.Ref) (string, bool) {
		m := q.Module()
		if r.Kind != ir.KindService || !m.Has(r) || m.Services[r.Index].DefaultHost == "" {
			return "", false
		}
		return m.Services[r.Index].DefaultHost, true
	}),
}
