package compat

import (
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// CodeUnusedAccept is a warning: an entry covers no breaking change.
const CodeUnusedAccept = "kiln::against::unused-accept"

// Unused is an entry that covers no breaking change.
type Unused struct {
	diag.Diagnostic
	// Entry is the index of the entry.
	Entry int
	// Delete says how sure it is that the entry can go. Unspecified means
	// that it should stay until somebody has looked.
	Delete diag.Applicability
}

// files holds the files of the old version that were compared.
type files map[ir.FileID]bool

// repeated returns a as an entry that says what the entry before it says.
func repeated(a, before Accept) Unused {
	d := diag.New(CodeUnusedAccept, diag.Warning, a.NodeSpan, "this entry accepts what an earlier one does").
		WithLabel(before.NodeSpan, "the earlier entry")
	return Unused{Diagnostic: d, Delete: diag.MachineApplicable}
}

// unused returns a with why it covers nothing. It is certain that the entry
// is of no use only when what it names, or the declaration that would hold it,
// was compared: the inputs may be a part of the protos that kiln.yaml is for.
func (c *comparison) unused(a Accept, in files) Unused {
	d := diag.New(CodeUnusedAccept, diag.Warning, a.NodeSpan, "this entry accepts nothing: %s has no break %q since %s", a.Node, Short(a.Break), c.name)
	if b := c.meant(a); b != nil {
		d = d.WithHelp("the break to accept may be {break: %s, node: %s}", Short(b.Code), b.Node)
		return Unused{Diagnostic: d, Delete: diag.Unspecified}
	}
	if strings.Contains(a.Node, "/") {
		for file := range in {
			if c.declares(file, a.Node) {
				d = d.WithNote("files that were not compared may declare this resource too")
				return Unused{Diagnostic: d, Delete: diag.MaybeIncorrect}
			}
		}
	}
	for _, name := range c.around(a.Node) {
		if r, ok := c.old.Lookup(name); ok {
			if in[c.old.Node(r).File] {
				if a.key().code == CodeFieldBehavior && !c.sends(r) {
					d = d.WithNote("what a field asks of clients is compared only in what they send, and no method that was compared takes this message")
					return Unused{Diagnostic: d, Delete: diag.MaybeIncorrect}
				}
				return Unused{Diagnostic: d, Delete: diag.MachineApplicable}
			}
			break
		}
	}
	for file := range in {
		if pkg := c.old.Files[file].Package; pkg == "" || strings.HasPrefix(a.Node, pkg+".") {
			d = d.WithNote("the break is in %s already, or the node has another name there", c.name)
			return Unused{Diagnostic: d, Delete: diag.MaybeIncorrect}
		}
	}
	d = d.WithNote("the files that were compared have nothing of that name")
	return Unused{Diagnostic: d, Delete: diag.Unspecified}
}

// sends reports whether the node at r of the old version is a message that
// clients can send, or a field of one.
func (c *comparison) sends(r ir.Ref) bool {
	name := c.old.Node(r).Name
	if r.Kind == ir.KindField {
		name = scope(name)
	}
	return c.sent[name]
}

// meant returns a break that is not accepted and that a may be meant for, or
// nil. It is another one of the same node, or one of what the node was in: its
// removal, which is reported in place of what is lost with it, or the same
// break. For a name the old version lacks, such as the new name of a field, it
// is the same break of a neighbor.
func (c *comparison) meant(a Accept) *Break {
	code := a.key().code
	for _, name := range c.around(a.Node) {
		for i := range c.breaks {
			b := &c.breaks[i]
			if b.Node == name && !b.Accepted && (name == a.Node || b.Code == CodeRemoved || b.Code == code) {
				return b
			}
		}
	}
	if _, ok := c.old.Lookup(a.Node); ok {
		return nil
	}
	for i := range c.breaks {
		if b := &c.breaks[i]; b.Code == code && !b.Accepted && scope(b.Node) == scope(a.Node) {
			return b
		}
	}
	return nil
}

// scope returns a full name without its last element.
func scope(name string) string { return name[:max(strings.LastIndex(name, "."), 0)] }

// around returns node and the names of what it is declared in, from the
// inside out. The name of an enum value does not hold the one of its enum,
// and a resource type names no message.
func (c *comparison) around(node string) []string {
	out := []string{node}
	if r, ok := c.old.Lookup(node); ok && r.Kind == ir.KindEnumValue {
		node = c.old.Enums[c.old.EnumValues[r.Index].Parent].Name
		out = append(out, node)
	}
	for _, r := range c.old.ResourcesOf(node) {
		if m := c.old.Resources[r.Index].Message; !m.IsZero() {
			out = append(out, c.old.Node(m).Name)
		}
	}
	for i := strings.LastIndex(node, "."); i > 0 && !strings.Contains(node, "/"); i = strings.LastIndex(node, ".") {
		node = node[:i]
		out = append(out, node)
	}
	return out
}

// declares reports whether file has a resource of the type typ.
func (c *comparison) declares(file ir.FileID, typ string) bool {
	return slices.ContainsFunc(c.old.ResourcesOf(typ), func(r ir.Ref) bool { return c.old.Node(r).File == file })
}
