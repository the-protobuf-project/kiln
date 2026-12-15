package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/diag"
	"github.com/the-protobuf-project/kiln/driver"
	"github.com/the-protobuf-project/kiln/ir/text"
)

// newIR returns the "kiln ir" command group.
func newIR() *cobra.Command {
	cmd := &cobra.Command{Use: "ir", Short: "Inspect the intermediate representation"}
	cmd.AddCommand(newIRDump())
	return cmd
}

// newIRDump returns "kiln ir dump".
func newIRDump() *cobra.Command {
	var (
		format   string
		level    string
		includes []string
		deps     bool
	)
	cmd := &cobra.Command{
		Use:   "dump [paths...]",
		Short: "Print the IR of the protos under the paths (default: the current directory)",
		Long: "Print the IR of the protos under the paths.\n\n" +
			"The text format is canonical and stable. It prints the files under the\n" +
			"paths; --deps adds every file they import. The json format is provisional:\n" +
			"it always holds the whole module, and its shape will change when the\n" +
			"kiln.ir.v1 schema is published.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if level != "l1" {
				return fmt.Errorf("level %q is not built yet; only l1 is", level)
			}
			if format != "text" && format != "json" {
				return fmt.Errorf("format %q is not known; use text or json", format)
			}
			if len(args) == 0 {
				args = []string{"."}
			}
			var found diag.Collector
			res, err := driver.Load(cmd.Context(), driver.Options{Inputs: args, ImportPaths: includes}, &found)
			if rerr := report(cmd.ErrOrStderr(), res.Sources, found.All()); rerr != nil {
				return rerr
			}
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if format == "json" {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				return enc.Encode(res.Module)
			}
			dump := text.PrintFiles(res.Module, res.Roots)
			if deps {
				dump = text.Print(res.Module)
			}
			_, err = io.WriteString(out, dump)
			return err
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	cmd.Flags().StringVar(&level, "level", "l1", "IR level to print")
	cmd.Flags().BoolVar(&deps, "deps", false, "also print the files the inputs import")
	cmd.Flags().StringSliceVarP(&includes, "include", "I", nil, "directory to resolve imports against (repeatable)")
	return cmd
}
