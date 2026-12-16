package classify

import "github.com/the-protobuf-project/kiln/compiler/ir"

// standard is the rule for one class of standard method.
type standard struct {
	class Class
	// prefix is the word the method's name begins with.
	prefix string
	// verbs lists the HTTP methods the AIP allows.
	verbs []string
	// match checks the shape. noun is the method's name after prefix. It
	// returns the resource the method operates on, and whether the shape
	// fits.
	match func(s *shape, noun string) (Result, bool)
}

// standards lists the standard methods.
var standards = []standard{
	{Get, "Get", []string{"GET"}, get},
	{List, "List", []string{"GET"}, list},
	{Create, "Create", []string{"POST"}, create},
	{Update, "Update", []string{"PATCH", "PUT"}, update},
	{Delete, "Delete", []string{"DELETE"}, remove},
	{Undelete, "Undelete", []string{"POST"}, undelete},
	{BatchGet, "BatchGet", []string{"GET"}, batchGet},
	{BatchCreate, "BatchCreate", []string{"POST"}, batchWrite("Create")},
	{BatchUpdate, "BatchUpdate", []string{"POST"}, batchWrite("Update")},
	{BatchDelete, "BatchDelete", []string{"POST"}, batchDelete},
}

// get is AIP-131: GetBook(GetBookRequest) returns (Book). The request has
// a name field and the response is the resource itself.
func get(s *shape, noun string) (Result, bool) {
	if !s.requestNamed() || s.nameField(s.in) == nil || !s.isResource(s.out, noun) {
		return Result{}, false
	}
	return s.ofMessage(s.out), true
}

// list is AIP-132: ListBooks(ListBooksRequest) returns (ListBooksResponse).
// The request has int32 page_size and string page_token. The response has
// string next_page_token and a repeated message field, whose type is the
// resource.
func list(s *shape, _ string) (Result, bool) {
	elem, ok := s.repeated(s.out)
	if !ok || !s.requestNamed() || !s.responseNamed() ||
		!s.has(s.in, "page_size", ir.Int32) || !s.has(s.in, "page_token", ir.String) ||
		!s.has(s.out, "next_page_token", ir.String) {
		return Result{}, false
	}
	return s.ofMessage(elem), true
}

// create is AIP-133: CreateBook(CreateBookRequest) returns (Book). The
// response, or what its Operation resolves to, is the resource, and the
// request has a single field of that type.
func create(s *shape, _ string) (Result, bool) {
	rep, ok := s.reply()
	if !ok || rep.empty || !s.requestNamed() || !s.holds(s.in, rep.ref) {
		return Result{}, false
	}
	return s.ofMessage(rep.ref), true
}

// update is AIP-134: UpdateBook(UpdateBookRequest) returns (Book). It has
// the shape of a Create. A field called update_mask is not required, but
// one that is not a single google.protobuf.FieldMask does not fit.
func update(s *shape, noun string) (Result, bool) {
	mask := s.find(s.in, func(f *ir.Field) bool { return f.Short() == "update_mask" })
	if mask != nil && (!single(mask) || !s.isMessage(mask.Type.Ref) || s.m.Messages[mask.Type.Ref.Index].Name != fieldMaskName) {
		return Result{}, false
	}
	return create(s, noun)
}

// remove is AIP-135: DeleteBook(DeleteBookRequest) returns
// (google.protobuf.Empty). The request has a name field. The response, or
// what its Operation resolves to, is Empty, or the resource itself for a
// soft delete. When it is Empty the resource comes from the name field.
func remove(s *shape, noun string) (Result, bool) {
	rep, ok := s.reply()
	name := s.nameField(s.in)
	if !ok || name == nil || !s.requestNamed() {
		return Result{}, false
	}
	if rep.empty {
		return s.ofField(name, noun), true
	}
	if !s.isResource(rep.ref, noun) {
		return Result{}, false
	}
	return s.ofMessage(rep.ref), true
}

// undelete is AIP-164: UndeleteBook(UndeleteBookRequest) returns (Book).
// The request has a name field and the response, or what its Operation
// resolves to, is the resource itself.
func undelete(s *shape, noun string) (Result, bool) {
	rep, ok := s.reply()
	if !ok || rep.empty || !s.requestNamed() || s.nameField(s.in) == nil || !s.isResource(rep.ref, noun) {
		return Result{}, false
	}
	return s.ofMessage(rep.ref), true
}
