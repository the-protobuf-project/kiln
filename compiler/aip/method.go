package aip

import (
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/compiler/aip/classify"
	"github.com/the-protobuf-project/kiln/compiler/aip/pattern"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Classification is everything package classify says about a method: its
// class, its custom verb and the resource it operates on. MethodClass and
// Resource each give one part of it, and are what a plugin asks for; this
// key exists so that the method is classified once and both reads are
// recorded. The AIPs it follows are 131 to 136, 164, 231 and 233 to 235.
var Classification = &fact.Key[classify.Result]{
	ID: "aip.classification", Kind: ir.KindMethod,
	Rules: rule("aip/classify-method", func(q *fact.Query, r ir.Ref) (classify.Result, bool) {
		if method(q, r) == nil {
			return classify.Result{}, false
		}
		return classify.Method(q.Module(), r), true
	}),
}

// MethodClass is the kind of a method: a standard Get (AIP-131), List
// (AIP-132), Create (AIP-133), Update (AIP-134) or Delete (AIP-135), an
// Undelete (AIP-164), a BatchGet (AIP-231), BatchCreate (AIP-233),
// BatchUpdate (AIP-234) or BatchDelete (AIP-235), or a custom method
// (AIP-136). Package classify says what makes a method each of these.
var MethodClass = &fact.Key[classify.Class]{
	ID: "aip.method_class", Kind: ir.KindMethod,
	Rules: rule("aip/class-from-shape", func(q *fact.Query, r ir.Ref) (classify.Class, bool) {
		c := fact.Get(q, Classification, r).V.Class
		return c, c != classify.Unknown
	}),
}

// CustomVerb is the custom verb of a method (AIP-136): the part of its
// HTTP path after the colon, "archive" for "/v1/{name=shelves/*}:archive".
// A batch method and an Undelete have one too ("batchGet", "undelete").
// A custom method with no such path takes the verb its name begins with:
// "archive" for ArchiveBook. Any other method has "".
var CustomVerb = &fact.Key[string]{
	ID: "aip.custom_verb", Kind: ir.KindMethod,
	Rules: rule("aip/custom-verb-from-path", func(q *fact.Query, r ir.Ref) (string, bool) {
		m := method(q, r)
		if m == nil {
			return "", false
		}
		if len(m.HTTP) > 0 {
			if t, err := pattern.ParseTemplate(m.HTTP[0].Path); err == nil && t.Verb != "" {
				return t.Verb, true
			}
		}
		if fact.Get(q, MethodClass, r).V == classify.Custom {
			return classify.NameVerb(m.Short()), true
		}
		return "", true
	}),
}

// Resource is the google.api.resource a method operates on (AIP-121): the
// one a Get returns, a List lists, a Delete removes. It is the Ref of an
// ir.Resource, and the zero Ref when the method's shape does not say, or
// names a message that is not annotated as a resource.
var Resource = &fact.Key[ir.Ref]{
	ID: "aip.resource", Kind: ir.KindMethod,
	Rules: rule("aip/resource-from-class", func(q *fact.Query, r ir.Ref) (ir.Ref, bool) {
		res := fact.Get(q, Classification, r).V.Resource
		return res, !res.IsZero()
	}),
}

// The values of google.protobuf.MethodOptions.IdempotencyLevel that say
// something.
const (
	noSideEffects = 1
	idempotent    = 2
)

// idempotency returns the option idempotency_level of the method at r, or 0,
// which is IDEMPOTENCY_UNKNOWN, when it has none.
func idempotency(q *fact.Query, r ir.Ref) uint64 {
	m := method(q, r)
	if m == nil {
		return 0
	}
	for _, o := range m.Options {
		if o.Name == "idempotency_level" && o.Number == 34 {
			if v, n := protowire.ConsumeVarint(o.Raw); n > 0 {
				return v
			}
		}
	}
	return 0
}

// httpVerb returns the HTTP method of the first HTTP rule of the method at
// r, or "" when it has none.
func httpVerb(q *fact.Query, r ir.Ref) string {
	if m := method(q, r); m != nil && len(m.HTTP) > 0 {
		return m.HTTP[0].Verb
	}
	return ""
}
