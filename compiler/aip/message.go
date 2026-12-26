package aip

import (
	"encoding/json"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Stored says a message is a resource (AIP-123): it is annotated with
// google.api.resource, so the service keeps instances of it under a name.
var Stored = &fact.Key[bool]{
	ID: "aip.stored", Kind: ir.KindMessage,
	Rules: rule("aip/stored-from-resource", func(q *fact.Query, r ir.Ref) (bool, bool) {
		msg := message(q, r)
		return msg != nil && !msg.Resource.IsZero(), msg != nil
	}),
}

// PrimaryKey is the field that holds the name of a resource message: the
// field that the resource's name_field names, when it is set and the
// message has that field, as lint reads it; else the field marked
// IDENTIFIER (AIP-203), or else the string field called "name" (AIP-122).
// It is the Ref of that field, and the zero Ref for a message that is not
// Stored or has none of them.
var PrimaryKey = &fact.Key[ir.Ref]{
	ID: "aip.primary_key", Kind: ir.KindMessage,
	Rules: rule("aip/primary-key-from-name", func(q *fact.Query, r ir.Ref) (ir.Ref, bool) {
		msg := message(q, r)
		if msg == nil || !fact.Get(q, Stored, r).V {
			return ir.Ref{}, false
		}
		nameField := ""
		if m := q.Module(); m.Has(msg.Resource) {
			nameField = m.Resources[msg.Resource.Index].NameField
		}
		var declared, marked, named ir.Ref
		fields(q, msg, func(at ir.Ref, f *ir.Field) {
			if nameField != "" && f.Short() == nameField {
				declared = at
			}
			if marked.IsZero() && f.Behavior.Has(ir.Identifier) {
				marked = at
			}
			if f.Short() == "name" && f.Type.Scalar == ir.String {
				named = at
			}
		})
		for _, r := range []ir.Ref{declared, marked, named} {
			if !r.IsZero() {
				return r, true
			}
		}
		return ir.Ref{}, false
	}),
}

// Times is the set of the standard timestamp fields a message has.
type Times uint8

const (
	// CreateTime is create_time: when the resource was created (AIP-148).
	CreateTime Times = 1 << iota
	// UpdateTime is update_time: when it was last changed (AIP-148).
	UpdateTime
	// DeleteTime is delete_time: when it was marked deleted (AIP-164).
	DeleteTime
	// ExpireTime is expire_time: when it stops existing (AIP-214).
	ExpireTime
)

// timeFields names each bit of Times, lowest bit first.
var timeFields = [...]string{"create_time", "update_time", "delete_time", "expire_time"}

// Has reports whether t includes every field in want.
func (t Times) Has(want Times) bool { return t&want == want }

// Names returns the names of the fields in t, such as "create_time". It is
// empty, not nil, for the empty set.
func (t Times) Names() []string {
	out := []string{}
	for i, name := range timeFields {
		if t&(1<<i) != 0 {
			out = append(out, name)
		}
	}
	return out
}

// String returns Names, comma separated.
func (t Times) String() string { return strings.Join(t.Names(), ",") }

// MarshalJSON writes Names as a list.
func (t Times) MarshalJSON() ([]byte, error) { return json.Marshal(t.Names()) }

// Timestamps says which of the standard timestamp fields a message has:
// create_time and update_time (AIP-148), delete_time (AIP-164) and
// expire_time (AIP-214). A field counts only when it is a single
// google.protobuf.Timestamp.
var Timestamps = &fact.Key[Times]{
	ID: "aip.timestamps", Kind: ir.KindMessage,
	Rules: rule("aip/timestamps-from-fields", func(q *fact.Query, r ir.Ref) (Times, bool) {
		msg := message(q, r)
		if msg == nil {
			return 0, false
		}
		var out Times
		fields(q, msg, func(_ ir.Ref, f *ir.Field) {
			typ := message(q, f.Type.Ref)
			if typ == nil || typ.Name != "google.protobuf.Timestamp" || f.Card == ir.Repeated || f.Card == ir.Map {
				return
			}
			for i, name := range timeFields {
				if f.Short() == name {
					out |= 1 << i
				}
			}
		})
		return out, true
	}),
}

// SoftDelete says deleting a resource message marks it deleted instead of
// removing it (AIP-164): the message has a delete_time timestamp.
var SoftDelete = &fact.Key[bool]{
	ID: "aip.soft_delete", Kind: ir.KindMessage,
	Rules: rule("aip/soft-delete-from-delete-time", func(q *fact.Query, r ir.Ref) (bool, bool) {
		if message(q, r) == nil {
			return false, false
		}
		return fact.Get(q, Timestamps, r).V.Has(DeleteTime), true
	}),
}
