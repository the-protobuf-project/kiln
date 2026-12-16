package classify

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// names returns the field of the request that lists resource names: a
// repeated string field that is called "names" or has a resource_reference
// type. It returns nil when there is none.
func (s *shape) names() *ir.Field {
	return s.find(s.in, func(f *ir.Field) bool {
		return f.Card == ir.Repeated && f.Type.Scalar == ir.String && (f.Short() == "names" || f.Reference.Type != "")
	})
}

// requests returns the field of the request that lists the requests of the
// standard method called word: a repeated field of a message called
// <word><Noun>Request. It returns nil when there is none.
func (s *shape) requests(word string) *ir.Field {
	return s.find(s.in, func(f *ir.Field) bool {
		if f.Card != ir.Repeated || f.Type.Scalar != ir.MessageType || !s.isMessage(f.Type.Ref) {
			return false
		}
		_, ok := cutWord(s.short(f.Type.Ref), word)
		return ok && strings.HasSuffix(s.short(f.Type.Ref), "Request")
	})
}

// batchGet is AIP-231: BatchGetBooks(BatchGetBooksRequest) returns
// (BatchGetBooksResponse). The request lists names, or Get requests. The
// response has a repeated message field, whose type is the resource.
func batchGet(s *shape, _ string) (Result, bool) {
	elem, ok := s.repeated(s.out)
	if !ok || !s.requestNamed() || !s.responseNamed() || (s.names() == nil && s.requests("Get") == nil) {
		return Result{}, false
	}
	return s.ofMessage(elem), true
}

// batchWrite is AIP-233 for word "Create" and AIP-234 for word "Update":
// BatchCreateBooks(BatchCreateBooksRequest) returns
// (BatchCreateBooksResponse). The request lists Create or Update requests.
// The response, or what its Operation resolves to, has a repeated message
// field, whose type is the resource. A response that is not an Operation
// is called <Method>Response.
func batchWrite(word string) func(s *shape, noun string) (Result, bool) {
	return func(s *shape, _ string) (Result, bool) {
		rep, ok := s.reply()
		if !ok || rep.empty || !s.requestNamed() || (!rep.lro && !s.responseNamed()) || s.requests(word) == nil {
			return Result{}, false
		}
		elem, ok := s.repeated(rep.ref)
		if !ok {
			return Result{}, false
		}
		return s.ofMessage(elem), true
	}
}

// batchDelete is AIP-235: BatchDeleteBooks(BatchDeleteBooksRequest) returns
// (google.protobuf.Empty). The request lists names, or Delete requests. The
// response, or what its Operation resolves to, is Empty, or for a soft
// delete a message with a repeated message field, whose type is the
// resource. When it is Empty the resource comes from the names field, or
// from the name field of the listed Delete request.
func batchDelete(s *shape, noun string) (Result, bool) {
	rep, ok := s.reply()
	names, reqs := s.names(), s.requests("Delete")
	if !ok || !s.requestNamed() || (names == nil && reqs == nil) {
		return Result{}, false
	}
	if rep.empty {
		if names == nil {
			names = s.nameField(reqs.Type.Ref)
		}
		return s.ofField(names, singulars(noun)...), true
	}
	elem, ok := s.repeated(rep.ref)
	if !ok || (!rep.lro && !s.responseNamed()) {
		return Result{}, false
	}
	return s.ofMessage(elem), true
}

// singulars returns the words a plural noun may be the plural of, most
// likely first: "Books" gives "Books", "Book"; "Boxes" adds "Box";
// "Categories" adds "Category".
func singulars(noun string) []string {
	out := []string{noun}
	if rest, ok := strings.CutSuffix(noun, "s"); ok {
		out = append(out, rest)
	}
	if rest, ok := strings.CutSuffix(noun, "es"); ok {
		out = append(out, rest)
	}
	if rest, ok := strings.CutSuffix(noun, "ies"); ok {
		out = append(out, rest+"y")
	}
	return out
}
