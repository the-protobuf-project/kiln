package aip

import (
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Paging is the fields that page a method (AIP-158), each as the Ref of a
// field.
type Paging struct {
	// PageSize and PageToken are the fields of the request that say how
	// many items to return and where to go on.
	PageSize  ir.Ref
	PageToken ir.Ref
	// Skip is the field of the request that says how many items to pass
	// over, or the zero Ref when the request has none.
	Skip ir.Ref
	// NextPageToken is the field of the response that holds the token of
	// the next page.
	NextPageToken ir.Ref
	// Items is the field of the response that holds the page: its first
	// repeated field. It is the zero Ref when the response has none.
	Items ir.Ref
}

// Pagination says whether a method returns its results in pages (AIP-158),
// and names the fields that do it. A method is paged when its request has an
// int32 page_size and a string page_token, and its response a string
// next_page_token: a standard List, and a custom method such as a search
// alike. It is nil for any other method.
var Pagination = &fact.Key[*Paging]{
	ID: "aip.pagination", Kind: ir.KindMethod,
	Rules: rule("aip/pagination-from-fields", func(q *fact.Query, r ir.Ref) (*Paging, bool) {
		m := method(q, r)
		if m == nil {
			return nil, false
		}
		in, out := message(q, m.Input), message(q, m.Output)
		if in == nil || out == nil {
			return nil, false
		}
		p := &Paging{
			PageSize:      named(q, in, "page_size", ir.Int32),
			PageToken:     named(q, in, "page_token", ir.String),
			Skip:          named(q, in, "skip", ir.Int32),
			NextPageToken: named(q, out, "next_page_token", ir.String),
		}
		if p.PageSize.IsZero() || p.PageToken.IsZero() || p.NextPageToken.IsZero() {
			return nil, false
		}
		fields(q, out, func(at ir.Ref, f *ir.Field) {
			if p.Items.IsZero() && f.Card == ir.Repeated {
				p.Items = at
			}
		})
		return p, true
	}),
}

// named returns the field of msg that is called name and holds one value of
// the scalar want, or the zero Ref when it has none.
func named(q *fact.Query, msg *ir.Message, name string, want ir.Scalar) ir.Ref {
	var found ir.Ref
	fields(q, msg, func(at ir.Ref, f *ir.Field) {
		if f.Short() == name && f.Type.Scalar == want && (f.Card == ir.Singular || f.Card == ir.Optional) {
			found = at
		}
	})
	return found
}
