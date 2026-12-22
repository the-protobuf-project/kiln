package main

import (
	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/lsp"
)

// newLSP returns "kiln lsp", the one subcommand: a language server that talks
// to an editor on stdin and stdout. It is not a compile, so it is not a flag.
// It takes the flags that say what a compile reads.
func newLSP() *cobra.Command {
	var o options
	cmd := &cobra.Command{
		Use:   "kiln lsp [flags]",
		Short: "Run a language server for editors, on stdin and stdout",
		Long: "kiln lsp is a language server: an editor starts it and shows what kiln\n" +
			"finds in the protos of the folder it has open while you type. Relative\n" +
			"paths are below that folder. A directory called lsp is ./lsp.",
		Args:          cobra.NoArgs,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			deny, strict := denied(o.deny)
			return lsp.Serve(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), lsp.Options{
				Driver:       driver.Options{ImportPaths: o.includes, Config: o.config, Edition: o.edition, BuiltinComments: builtinComments(cmd, o.builtin)},
				Deny:         deny,
				DenyWarnings: strict,
				Version:      version,
			})
		},
	}
	cmd.SetVersionTemplate("kiln {{.Version}}\n")
	f := cmd.Flags()
	f.SortFlags = false
	f.StringSliceVarP(&o.includes, "include", "I", nil, "directory to resolve imports against (repeatable)")
	f.StringVar(&o.config, "config", "", "configuration file (default: kiln.yaml in the folder, if any)")
	f.IntVar(&o.edition, "edition", 0, "edition of the derivation rules (default: kiln.yaml's, else the newest)")
	addBuiltinComments(cmd, &o.builtin)
	f.StringSliceVarP(&o.deny, "deny", "D", nil, "make the problems of a lint rule errors: a rule, a group such as core::0131, or warnings (repeatable)")
	f.BoolP("version", "V", false, "print the version")
	return cmd
}
