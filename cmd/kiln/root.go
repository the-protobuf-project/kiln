package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// version is what kiln --version prints. Releases set it at link time.
var version = "0.0.0-dev"

// options holds the values of the flags.
type options struct {
	includes []string
	config   string
	edition  int
	emit     []string
	codegen  []string
	deps     bool
	explain  string
	print    string
}

// run executes kiln with args and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	root := newRoot()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	err := root.ExecuteContext(context.Background())
	switch {
	case err == nil:
		return 0
	case errors.Is(err, driver.ErrFailed):
		return 1 // the diagnostics have been printed
	default:
		fmt.Fprintln(stderr, "kiln:", err)
		return 2
	}
}

// newRoot returns the kiln command. There are no subcommands: everything
// that is one compile is a flag on it.
func newRoot() *cobra.Command {
	var o options
	root := &cobra.Command{
		Use:   "kiln [flags] [paths...]",
		Short: "A compiler for protobuf APIs",
		Long: "kiln compiles the protos under the paths (default: the current directory)\n" +
			"and prints what is wrong with them. Flags say what else to produce.",
		Args:          cobra.ArbitraryArgs,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, paths []string) error {
			if o.print != "" {
				return printInfo(cmd.OutOrStdout(), o.print)
			}
			return compile(cmd, paths, o)
		},
	}
	root.SetVersionTemplate("kiln {{.Version}}\n")
	f := root.Flags()
	f.SortFlags = false
	f.StringSliceVar(&o.emit, "emit", nil, "what to produce (repeatable): "+strings.Join(emitKinds(), ", ")+",\nas KIND or KIND=FILE; or NAME=DIR to run protoc-gen-NAME")
	f.StringArrayVarP(&o.codegen, "codegen", "C", nil, "parameter for a plugin, as NAME.KEY=VALUE (repeatable)")
	f.BoolVar(&o.deps, "deps", false, "with --emit=ir, also print the files the inputs import")
	f.StringVar(&o.explain, "explain", "", "explain a fact of a node, as KEY@NODE")
	f.StringVar(&o.print, "print", "", "print information and compile nothing: fact-keys")
	f.StringSliceVarP(&o.includes, "include", "I", nil, "directory to resolve imports against (repeatable)")
	f.IntVar(&o.edition, "edition", 0, "edition of the derivation rules (default: kiln.yaml's, else the newest)")
	f.StringVar(&o.config, "config", "", "configuration file (default: kiln.yaml in the current directory, if any)")
	f.BoolP("version", "V", false, "print the version")
	return root
}

// printInfo answers --print.
func printInfo(w io.Writer, what string) error {
	if what != "fact-keys" {
		return fmt.Errorf("--print does not know %q; it knows: fact-keys", what)
	}
	for _, key := range driver.FactKeys() {
		fmt.Fprintln(w, key)
	}
	return nil
}
