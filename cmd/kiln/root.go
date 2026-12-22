package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/lsp"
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
	builtin  bool
	explain  string
	print    string
	deny     []string
	fix      string
	format   string
	against  string
}

// run executes kiln with args and returns its exit code. "kiln lsp" is the
// language server, and "kiln plugin" the tools for plugins; a path called lsp
// or plugin is ./lsp or ./plugin.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	root := newRoot()
	if len(args) > 0 {
		switch args[0] {
		case "lsp":
			root, args = newLSP(), args[1:]
		case "plugin":
			root = newPlugin()
		}
	}
	root.SetArgs(args)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)
	err := root.ExecuteContext(context.Background())
	switch {
	case err == nil:
		return 0
	case errors.Is(err, driver.ErrFailed):
		return 1 // the diagnostics have been printed
	case errors.Is(err, lsp.ErrAborted):
		fmt.Fprintln(stderr, "kiln:", err)
		return 1 // the protocol asks for 1 after an exit without shutdown
	default:
		fmt.Fprintln(stderr, "kiln:", err)
		return 2
	}
}

// newRoot returns the kiln command. Everything that is one compile is a flag
// on it; only what is not a compile is a command of its own: the language
// server, see newLSP, and the tools for plugins, see newPlugin.
func newRoot() *cobra.Command {
	var o options
	root := &cobra.Command{
		Use:   "kiln [flags] [paths...]",
		Short: "A compiler for API definitions",
		Long: "kiln compiles and lints the protos under the paths (default: the current\n" +
			"directory), or the OpenAPI documents or the GraphQL schema at them, and\n" +
			"prints what is wrong with them. Flags say what else to do. A path that\n" +
			"ends in .binpb or .pb is a descriptor set, and - is one read from stdin.\n" +
			"\"kiln lsp\" runs a language server for editors; see kiln lsp --help.\n" +
			"\"kiln plugin new\" and \"kiln plugin test\" start and test a plugin; see\n" +
			"kiln plugin --help.",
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
	f.StringVar(&o.fix, "fix", "", "apply the fixes that are safe, or with --fix=unsafe also those that may change a name or a type")
	f.Lookup("fix").NoOptDefVal = fixSafe
	f.StringVar(&o.against, "against", "", "report what breaks for clients of an earlier version: a git revision, a directory, or a document")
	f.StringSliceVarP(&o.deny, "deny", "D", nil, "make the problems of a lint rule errors: a rule, a group such as core::0131, or warnings (repeatable)")
	f.StringVar(&o.format, "error-format", "human", "how to print problems: human, json (as api-linter does) or sarif")
	f.BoolVar(&o.deps, "deps", false, "with --emit=ir, ir-json or facts, also print the files the inputs import")
	addBuiltinComments(root, &o.builtin)
	f.StringVar(&o.explain, "explain", "", "explain a fact of a node, as KEY@NODE, or a lint rule")
	f.StringVar(&o.print, "print", "", "print information and compile nothing: fact-keys, lints")
	f.StringSliceVarP(&o.includes, "include", "I", nil, "directory to resolve imports against (repeatable)")
	f.IntVar(&o.edition, "edition", 0, "edition of the derivation rules (default: kiln.yaml's, else the newest)")
	f.StringVar(&o.config, "config", "", "configuration file (default: kiln.yaml in the current directory, if any)")
	f.BoolP("version", "V", false, "print the version")
	return root
}

// printInfo answers --print.
func printInfo(w io.Writer, what string) error {
	switch what {
	case "fact-keys":
		for _, key := range driver.FactKeys() {
			fmt.Fprintln(w, key)
		}
	case "lints":
		for _, r := range driver.LintRules() {
			fmt.Fprintf(w, "%-5s  %s\n", r.Default, r.Code)
		}
	default:
		return fmt.Errorf("--print does not know %q; it knows: fact-keys, lints", what)
	}
	return nil
}
