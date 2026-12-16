package compat

import (
	"regexp"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Break is one breaking change.
type Break struct {
	diag.Diagnostic
	// Node is the full name, in the old version, of what is broken. For a
	// resource it is the message, or the resource type when there is none.
	Node string
	// Accepted says an entry covers the break, which is then a note.
	Accepted bool
}

// unstable matches the last element of a package that is an alpha or a beta:
// v1alpha, v1beta1, v1p1beta1.
var unstable = regexp.MustCompile(`(^|\.)v\d+(p\d+)?(alpha|beta)\d*$`)

// report reports that the node was of the old version is broken. now is the
// node that took its place or, when gone is set, the one it is missing from;
// nil when there is neither.
func (c *comparison) report(code string, was, now *ir.Node, gone bool, format string, args ...any) {
	then := was.Span
	if then.File == "" { // a node with no text, as of a descriptor set
		then.File = c.old.Files[was.File].Name
	}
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
	} else if now != nil && !at.IsValid() {
		at = source.Span{File: c.new.Files[now.File].Name}
	}
	d := diag.New(code, diag.Error, at, format, args...)
	if now != nil && then.IsValid() {
		d = d.WithLabel(then, "this is what "+c.name+" has")
	}
	if pkg := c.old.Files[was.File].Package; unstable.MatchString(pkg) {
		d.Severity = diag.Warning
		d = d.WithNote("%s is not a stable version, so it may change", pkg)
	}
	if now != nil && strings.HasPrefix(now.Name, was.Name+".") {
		// The message names only the new member, and the break is not its.
		d = d.WithNote("what breaks is %s, whose clients do not know %s", was.Name, now.Short())
	}
	c.breaks = append(c.breaks, Break{Node: was.Name, Diagnostic: d})
}
