package aip

import (
	"github.com/the-protobuf-project/kiln/compiler/aip/classify"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// ReadOnly says a method changes nothing. It is true for:
//
//   - a method whose idempotency_level is NO_SIDE_EFFECTS, which is how
//     protobuf says so, and how a front end without HTTP rules does, such as
//     for a query of GraphQL;
//   - a Get (AIP-131), a List (AIP-132) and a BatchGet (AIP-231);
//   - a custom method served with HTTP GET, which AIP-136 keeps for
//     methods that only retrieve data, or with HEAD, which HTTP defines as
//     safe too (RFC 9110, 9.2.1);
//   - a custom method whose verb is "search", which AIP-136 allows to be
//     served with POST when the query is too long for a URL.
//
// It is false for every other method.
var ReadOnly = &fact.Key[bool]{
	ID: "aip.read_only", Kind: ir.KindMethod,
	Rules: rule("aip/read-only-from-class", func(q *fact.Query, r ir.Ref) (bool, bool) {
		class := fact.Get(q, MethodClass, r).V
		if class == classify.Unknown {
			return false, false
		}
		if idempotency(q, r) == noSideEffects {
			return true, true
		}
		switch class {
		case classify.Get, classify.List, classify.BatchGet:
			return true, true
		case classify.Custom:
			verb := httpVerb(q, r)
			return verb == "GET" || verb == "HEAD" || fact.Get(q, CustomVerb, r).V == "search", true
		}
		return false, true
	}),
}

// Idempotent says calling a method twice leaves the same state as calling
// it once. It is true for:
//
//   - a method that is ReadOnly;
//   - a method whose idempotency_level is IDEMPOTENT;
//   - a method served with HTTP GET, HEAD, PUT or DELETE, which HTTP
//     defines as idempotent;
//   - a Delete (AIP-135) with no HTTP rule, since DELETE is what it would
//     be served with.
//
// It is false for every other method: one served with POST or PATCH, and
// one with no HTTP rule that is not a Delete. An Update (AIP-134) served
// with PATCH is therefore not idempotent, and one served with PUT is.
var Idempotent = &fact.Key[bool]{
	ID: "aip.idempotent", Kind: ir.KindMethod,
	Rules: rule("aip/idempotent-from-verb", func(q *fact.Query, r ir.Ref) (bool, bool) {
		class := fact.Get(q, MethodClass, r).V
		if class == classify.Unknown {
			return false, false
		}
		if fact.Get(q, ReadOnly, r).V || idempotency(q, r) == idempotent {
			return true, true
		}
		switch httpVerb(q, r) {
		case "GET", "HEAD", "PUT", "DELETE":
			return true, true
		case "":
			return class == classify.Delete, true
		}
		return false, true
	}),
}

// Destructive says a method removes data. It is true for:
//
//   - a Delete (AIP-135) and a BatchDelete (AIP-235), soft or not;
//   - any method served with HTTP DELETE;
//   - a custom method whose verb is "expunge" (AIP-164) or "purge"
//     (AIP-165), both of which delete for good.
//
// It is false for every other method.
var Destructive = &fact.Key[bool]{
	ID: "aip.destructive", Kind: ir.KindMethod,
	Rules: rule("aip/destructive-from-class", func(q *fact.Query, r ir.Ref) (bool, bool) {
		switch fact.Get(q, MethodClass, r).V {
		case classify.Unknown:
			return false, false
		case classify.Delete, classify.BatchDelete:
			return true, true
		case classify.Custom:
			if verb := fact.Get(q, CustomVerb, r).V; verb == "expunge" || verb == "purge" {
				return true, true
			}
		}
		return httpVerb(q, r) == "DELETE", true
	}),
}
