package compat

import (
	"cmp"
	"slices"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// What this file compares can only be set in proto2 and in the editions. A
// file that moves from one to the other and means the same breaks nothing.

// encoding compares what else than its type a field's reader must know.
func (c *comparison) encoding(was, now *ir.Field) {
	switch {
	case now.Encoding.Required && !was.Encoding.Required:
		c.report(CodeFieldRequired, &was.Node, &now.Node, false, "field %s is now required, so messages without it are refused", now.Short())
	case was.Encoding.Required && !now.Encoding.Required:
		c.report(CodeFieldRequired, &was.Node, &now.Node, false, "field %s is no longer required, but clients still refuse messages without it", now.Short())
	}
	if was.HasDefault == now.HasDefault && was.Default == now.Default {
		return
	}
	c.report(CodeFieldDefault, &was.Node, &now.Node, false, "field %s has %s, which was %s, so one that is not set reads differently",
		now.Short(), defaultText(now), defaultText(was))
}

// defaultText says what f reads as when it is not set.
func defaultText(f *ir.Field) string {
	if !f.HasDefault {
		return "no default"
	}
	return "the default \"" + f.Default + "\""
}

// local reports a message or an enum that became local. From edition 2024 on,
// what is nested in a message is so unless it is marked with export.
func (c *comparison) local(was, now *ir.Node, became bool) {
	if became {
		c.report(CodeLocal, was, now, false, "%s is now local, so files that import it no longer compile", now.Short())
	}
}

// extendable reports the extension numbers a message no longer allows.
func (c *comparison) extendable(was, now *ir.Message) {
	for _, r := range was.Extendable {
		// next is the first number of r not yet found to be allowed.
		next := int64(r.First)
		for _, has := range sorted(now.Extendable) {
			if int64(has.First) <= next {
				next = max(next, int64(has.Last)+1)
			}
		}
		if next <= int64(r.Last) {
			c.report(CodeRemoved, &was.Node, &now.Node, true, "message %s no longer allows the extensions %d to %d", was.Short(), r.First, r.Last)
		}
	}
}

// sorted returns list in order of its first numbers.
func sorted(list []ir.Numbers) []ir.Numbers {
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b ir.Numbers) int { return cmp.Compare(a.First, b.First) })
	return out
}

// extension compares an old extension with the new one of the same name.
func (c *comparison) extension(was *ir.Extension) {
	i, ok := c.find(ir.KindExtension, was.Name)
	if !ok {
		if !c.lost(was.Scope) {
			c.report(CodeRemoved, &was.Node, c.parent(was.Scope), true, "extension %s was removed", was.Name)
		}
		return
	}
	now := &c.new.Extensions[i]
	if a, b := c.old.Messages[was.Parent].Name, c.new.Messages[now.Parent].Name; a != b {
		c.report(CodeFieldType, &was.Node, &now.Node, false, "extension %s extends %s, which was %s", now.Short(), b, a)
		return
	}
	if was.Number != now.Number {
		c.report(CodeRenumbered, &was.Node, &now.Node, false, "extension %s has number %d, which was %d", now.Short(), now.Number, was.Number)
	}
	c.field(&was.Field, &now.Field, false)
}
