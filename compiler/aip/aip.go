// Package aip is the standard fact catalogue: the questions about an API
// that the API Improvement Proposals answer, each as a fact.Key.
//
// Almost every key here is derived: the answer comes from the shape of the
// API, which is to say from what level 1 of the IR already holds (names,
// types, comments, HTTP rules, resources, field behaviour), and from other
// keys. A key that needs another key asks for it with fact.Get, so the Table
// records the read. Two keys cannot be derived and read an option:
// aip.bounds reads buf.validate.field, and aip.sensitive reads debug_redact.
//
// The keys, by the kind of node they apply to:
//
//	method    aip.classification aip.method_class aip.custom_verb aip.resource
//	          aip.read_only aip.idempotent aip.destructive aip.pagination
//	message   aip.stored aip.primary_key aip.timestamps aip.soft_delete
//	          aip.holds_sensitive
//	field     aip.required aip.wire_required aip.output_only aip.immutable
//	          aip.references aip.bounds aip.sensitive
//	resource  aip.parent aip.parents
//	service   aip.error_domain
//	any       aip.description aip.summary
//
// Each rule has an id such as "aip/read-only-from-class" and belongs to
// edition 2026.
package aip

import (
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Edition is the edition the rules of this package first apply in.
const Edition = 2026

// rule returns the one rule of a key.
func rule[T any](id string, derive func(q *fact.Query, r ir.Ref) (T, bool)) []fact.Rule[T] {
	return []fact.Rule[T]{{ID: id, Edition: Edition, Derive: derive}}
}

// Keys returns every key of the catalogue, in the order the package
// comment lists them.
func Keys() []fact.Registered {
	return []fact.Registered{
		Classification, MethodClass, CustomVerb, Resource,
		ReadOnly, Idempotent, Destructive, Pagination,
		Stored, PrimaryKey, Timestamps, SoftDelete, HoldsSensitive,
		Required, WireRequired, OutputOnly, Immutable, References, Bounds, Sensitive,
		Parent, Parents,
		ErrorDomain,
		Description, Summary,
	}
}

// Register makes every key of the catalogue known to t, so that
// Table.Explain and Table.Override can find each one by its id.
func Register(t *fact.Table) { t.Register(Keys()...) }

// method returns the method at r, or nil when r is not a method of the
// module.
func method(q *fact.Query, r ir.Ref) *ir.Method {
	if m := q.Module(); r.Kind == ir.KindMethod && m.Has(r) {
		return &m.Methods[r.Index]
	}
	return nil
}

// message returns the message at r, or nil when r is not a message of the
// module.
func message(q *fact.Query, r ir.Ref) *ir.Message {
	if m := q.Module(); r.Kind == ir.KindMessage && m.Has(r) {
		return &m.Messages[r.Index]
	}
	return nil
}

// field returns the field at r, or nil when r is not a field of the module.
func field(q *fact.Query, r ir.Ref) *ir.Field {
	if m := q.Module(); r.Kind == ir.KindField && m.Has(r) {
		return &m.Fields[r.Index]
	}
	return nil
}

// fields calls each with every field of msg and the Ref of that field.
func fields(q *fact.Query, msg *ir.Message, each func(r ir.Ref, f *ir.Field)) {
	m := q.Module()
	if uint64(msg.Fields.End()) > uint64(len(m.Fields)) {
		return
	}
	for i := range int(msg.Fields.Len) {
		at := msg.Fields.At(i)
		each(ir.Ref{Kind: ir.KindField, Index: at}, &m.Fields[at])
	}
}
