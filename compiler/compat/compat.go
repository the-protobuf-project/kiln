// Package compat finds what a new version of an API breaks for the clients of
// an old one.
//
// A client is a program that was built from the old protos, or one that calls
// the API as JSON over HTTP. A change is breaking when such a program stops
// compiling against the new protos, or stops working. Adding things is not
// breaking; removing and renaming them is. The rules follow AIP-180.
//
// Two versions are compared as level 1 modules. A declaration is found again
// by its full name, so moving one to another file of its package is fine.
package compat

import (
	"regexp"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The codes of breaking changes.
const (
	// CodeRemoved is a declaration that is gone, or has another full name.
	CodeRemoved = "kiln::breaking::removed"
	// CodeRenamed is a field or an enum value whose number has a new name.
	CodeRenamed = "kiln::breaking::renamed"
	// CodeRenumbered is a field or an enum value with another number.
	CodeRenumbered = "kiln::breaking::renumbered"
	// CodeFieldType is a field that holds something else.
	CodeFieldType = "kiln::breaking::field-type"
	// CodeFieldJSON is a field that has another name in JSON.
	CodeFieldJSON = "kiln::breaking::field-json-name"
	// CodeFieldOneof is a field that moved into or out of a oneof.
	CodeFieldOneof = "kiln::breaking::field-oneof"
	// CodeFieldBehavior is a request field that clients must now set, or
	// may no longer set or change.
	CodeFieldBehavior = "kiln::breaking::field-behavior"
	// CodeFieldRequired is a field that became required in the sense of
	// proto2, or no longer is.
	CodeFieldRequired = "kiln::breaking::field-required"
	// CodeFieldDefault is a field with another default.
	CodeFieldDefault = "kiln::breaking::field-default"
	// CodeEnumClosed is an enum that now refuses, or accepts, numbers that
	// are none of its values.
	CodeEnumClosed = "kiln::breaking::enum-closed"
	// CodeLocal is a message or an enum that other files can no longer use.
	CodeLocal = "kiln::breaking::local"
	// CodeMethodType is a method that takes or returns something else.
	CodeMethodType = "kiln::breaking::method-type"
	// CodeMethodHTTP is a method that no longer answers an HTTP request.
	CodeMethodHTTP = "kiln::breaking::method-http"
	// CodeMethodSignature is a method_signature that is gone.
	CodeMethodSignature = "kiln::breaking::method-signature"
	// CodeResourcePattern is a name pattern that a resource lost.
	CodeResourcePattern = "kiln::breaking::resource-pattern"
)

// comparison is one run of Compare.
type comparison struct {
	old, new *ir.Module
	name     string
	out      diag.Sink
	// sent holds the names of the messages that clients of both versions can
	// send.
	sent map[string]bool
}

// Compare reports to out what new breaks of the files roots of old. name is
// what the old version is called. The text of its files is looked up as
// "name:path", as git writes the path of a file in a revision.
//
// A breaking change is an error, or a warning in a package whose version is
// an alpha or a beta, which AIP-181 allows to change.
func Compare(old, new *ir.Module, roots []ir.FileID, name string, out diag.Sink) {
	c := &comparison{old: old, new: new, name: name, out: out, sent: sendable(new)}
	before := sendable(old)
	for message := range c.sent {
		if !before[message] {
			delete(c.sent, message)
		}
	}
	in := map[ir.FileID]bool{}
	for _, r := range roots {
		in[r] = true
	}
	for i := range old.Messages {
		if m := &old.Messages[i]; in[m.File] {
			c.message(m)
		}
	}
	for i := range old.Enums {
		if e := &old.Enums[i]; in[e.File] {
			c.enum(e)
		}
	}
	for i := range old.Extensions {
		if x := &old.Extensions[i]; in[x.File] {
			c.extension(x)
		}
	}
	for i := range old.Services {
		if s := &old.Services[i]; in[s.File] {
			c.service(s)
		}
	}
	for i := range old.Resources {
		if r := &old.Resources[i]; in[r.File] {
			c.resource(r)
		}
	}
}

// unstable matches the last element of a package that is an alpha or a beta:
// v1alpha, v1beta1, v1p1beta1.
var unstable = regexp.MustCompile(`(^|\.)v\d+(p\d+)?(alpha|beta)\d*$`)

// report reports that the node was of the old version is broken. now is the
// node that took its place or, when gone is set, the one it is missing from;
// nil when there is neither.
func (c *comparison) report(code string, was, now *ir.Node, gone bool, format string, args ...any) {
	then := was.Span
	then.File = c.name + ":" + then.File
	if gone && !then.IsValid() {
		then = source.Span{File: then.File}
	}
	at := source.Span{File: then.File, Start: was.NameSpan.Start, End: was.NameSpan.End}
	if !at.IsValid() {
		at = then
	}
	if now != nil && now.NameSpan.IsValid() {
		at = now.NameSpan
	} else if now != nil && now.Span.IsValid() {
		at = now.Span
	}
	d := diag.New(code, diag.Error, at, format, args...)
	if now != nil && then.IsValid() {
		d = d.WithLabel(then, "this is what "+c.name+" has")
	}
	if pkg := c.old.Files[was.File].Package; unstable.MatchString(pkg) {
		d.Severity = diag.Warning
		d = d.WithNote("%s is not a stable version, so it may change", pkg)
	}
	c.out.Report(d)
}

// find returns the node of the new version with the name and kind given.
func (c *comparison) find(kind ir.Kind, name string) (uint32, bool) {
	r, ok := c.new.Lookup(name)
	return r.Index, ok && r.Kind == kind
}

// lost reports whether the message at r was in the old version and is not in
// the new one. What was nested in it is then not reported again.
func (c *comparison) lost(r ir.Ref) bool {
	if r.IsZero() {
		return false
	}
	_, ok := c.find(ir.KindMessage, c.old.Node(r).Name)
	return !ok
}

// parent returns the node of the new version that has the name of the old
// node r, or nil.
func (c *comparison) parent(r ir.Ref) *ir.Node {
	if r.IsZero() {
		return nil
	}
	n, ok := c.new.Lookup(c.old.Node(r).Name)
	if !ok {
		return nil
	}
	return c.new.Node(n)
}

// sendable returns the names of the messages of m that are a request or part
// of one, leaving out what only the server sets.
func sendable(m *ir.Module) map[string]bool {
	out := map[string]bool{}
	var visit func(r ir.Ref)
	visit = func(r ir.Ref) {
		if r.IsZero() || r.Kind != ir.KindMessage || out[m.Node(r).Name] {
			return
		}
		out[m.Node(r).Name] = true
		for _, f := range fields(m, &m.Messages[r.Index]) {
			if !f.Behavior.Has(ir.OutputOnly) {
				visit(f.Type.Ref)
			}
		}
	}
	for i := range m.Methods {
		visit(m.Methods[i].Input)
	}
	return out
}

// fields returns the fields of msg.
func fields(m *ir.Module, msg *ir.Message) []ir.Field {
	return m.Fields[msg.Fields.Start : msg.Fields.Start+msg.Fields.Len]
}
