package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/diag"
	"github.com/the-protobuf-project/kiln/diag/render"
	"github.com/the-protobuf-project/kiln/driver"
	"github.com/the-protobuf-project/kiln/source"
)

// version is what kiln version prints. Releases set it at link time.
var version = "0.0.0-dev"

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

// newRoot returns the kiln command with every subcommand attached.
func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "kiln",
		Short:         "A compiler for protobuf APIs",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newIR(), newExplain(), &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "kiln", version)
		},
	})
	return root
}

// build loads the protos under paths, calls use with the result when the
// build succeeded, and then prints every diagnostic, including the ones use
// caused, to the command's stderr. With no paths it loads the current
// directory.
func build(cmd *cobra.Command, paths, includes []string, use func(*driver.Result) error) error {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var found diag.Collector
	res, err := driver.Load(cmd.Context(), driver.Options{Inputs: paths, ImportPaths: includes}, &found)
	if err == nil {
		err = use(res)
	}
	if rerr := report(cmd.ErrOrStderr(), res.Sources, found.All()); rerr != nil {
		return rerr
	}
	return err
}

// includeFlag adds the -I flag to cmd and returns where its values land.
func includeFlag(cmd *cobra.Command) *[]string {
	return cmd.Flags().StringSliceP("include", "I", nil, "directory to resolve imports against (repeatable)")
}

// report renders ds to w, in colour when w is a terminal that wants it.
func report(w io.Writer, set *source.Set, ds []diag.Diagnostic) error {
	return render.Write(w, set, ds, render.Options{Color: render.UseColor(w)})
}
