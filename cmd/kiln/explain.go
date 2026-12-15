package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/driver"
	"github.com/the-protobuf-project/kiln/fact"
	"github.com/the-protobuf-project/kiln/ir"
)

// newExplain returns the "kiln explain" command group.
func newExplain() *cobra.Command {
	cmd := &cobra.Command{Use: "explain", Short: "Say why kiln decided what it did"}
	cmd.AddCommand(newExplainFact())
	return cmd
}

// newExplainFact returns "kiln explain fact".
func newExplainFact() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fact KEY NODE [paths...]",
		Short: "Print a fact of a node, which step answered it, and what it read",
		Long: "Print a fact of a node, which step answered it, and what it read.\n\n" +
			"KEY is a fact key such as aip.read_only. NODE is the full name of a message,\n" +
			"field, enum, service or method, a resource type, or the path of a file.",
		Args: cobra.MinimumNArgs(2),
	}
	includes := includeFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return build(cmd, args[2:], *includes, func(res *driver.Result) error {
			r, ok := find(res.Module, args[1])
			if !ok {
				return fmt.Errorf("no node named %q", args[1])
			}
			info, ok := res.Facts.Explain(args[0], r)
			if !ok {
				return fmt.Errorf("no fact key %q; the keys are: %s", args[0], strings.Join(res.Facts.Keys(), ", "))
			}
			explain(cmd.OutOrStdout(), res.Module, info)
			return nil
		})
	}
	return cmd
}

// find looks name up as a declaration, then a resource type, then a file.
func find(m *ir.Module, name string) (ir.Ref, bool) {
	if r, ok := m.Lookup(name); ok {
		return r, true
	}
	if r, ok := m.Resource(name); ok {
		return r, true
	}
	return m.FileByPath(name)
}

// explain prints one fact with its provenance.
func explain(w io.Writer, m *ir.Module, info fact.Info) {
	fmt.Fprintf(w, "%s of %s %s\n", info.ID, info.Ref.Kind, m.Node(info.Ref).Name)
	if info.Source == fact.Unset {
		fmt.Fprintln(w, "  value   none: nothing answers this fact")
		return
	}
	fmt.Fprintf(w, "  value   %s\n", value(m, info.Value))
	from := info.Source.String()
	if info.Rule != "" {
		from += ", rule " + info.Rule
	}
	if info.Span.IsValid() {
		from += ", at " + info.Span.String()
	}
	fmt.Fprintf(w, "  from    %s\n", from)
	if info.Redundant {
		fmt.Fprintln(w, "  note    the annotation says what would be derived anyway; it can be deleted")
	}
	for _, read := range info.Reads {
		fmt.Fprintf(w, "  reads   %s of %s\n", read.ID, name(m, read.Ref))
	}
}

// value formats a fact's value. A reference to a node prints as its name.
func value(m *ir.Module, v any) string {
	if r, ok := v.(ir.Ref); ok {
		return name(m, r)
	}
	return fmt.Sprintf("%v", v)
}

// name returns the name of the node at r, or "none" when r points at nothing.
func name(m *ir.Module, r ir.Ref) string {
	if n := m.Node(r); n != nil {
		return n.Name
	}
	return "none"
}
