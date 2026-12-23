package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/diag/render"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// compile loads and lints the protos or documents at paths, fixes them,
// compares them with --against, answers --explain, writes every --emit, and
// prints the diagnostics to stderr. Nothing is emitted when an error was
// reported.
func compile(cmd *cobra.Command, paths []string, o options) error {
	outputs, err := parseEmits(o.emit, o.codegen)
	if err != nil {
		return err
	}
	if explainRule(cmd.OutOrStdout(), o.explain) {
		return nil
	}
	question, err := parseQuestion(o.explain)
	if err != nil {
		return err
	}
	write, ok := formats[o.format]
	if !ok {
		return fmt.Errorf("--error-format does not know %q; it knows: human, json, sarif", o.format)
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	if err := needDescriptors(paths, outputs, o.fix != ""); err != nil {
		return err
	}
	replace, err := readStdin(cmd.InOrStdin(), paths)
	if err != nil {
		return err
	}
	opts := driver.Options{Inputs: paths, ImportPaths: o.includes, Config: o.config, Edition: o.edition, BuiltinComments: builtinComments(cmd, o.builtin), Replace: replace}
	deny, strict := denied(o.deny)
	if o.fix != "" {
		if err := applyFixes(cmd, opts, deny, o); err != nil {
			return err
		}
	}
	var found diag.Collector
	sink := diag.SinkFunc(func(d diag.Diagnostic) {
		if strict && d.Severity == diag.Warning {
			d.Severity = diag.Error
		}
		found.Report(d)
	})
	res, err := driver.Load(cmd.Context(), opts, sink)
	if err == nil && question.key == "" {
		err = driver.LintStored(res, opts, deny, sink, lintStore())
	}
	if err == nil && o.against != "" {
		err = driver.Against(cmd.Context(), opts, res, o.against, sink)
	}
	if err == nil {
		err = produceAll(cmd, res, question, outputs, o.deps, &found)
	}
	if rerr := write(cmd.ErrOrStderr(), res.Sources, found.All()); rerr != nil {
		return rerr
	}
	if err == nil && found.HasErrors() {
		return driver.ErrFailed
	}
	return err
}

// produceAll answers q, then makes every output, and writes them only when
// all of them were made.
func produceAll(cmd *cobra.Command, res *driver.Result, q question, outputs []output, deps bool, found *diag.Collector) error {
	if q.key != "" {
		if err := q.answer(cmd.OutOrStdout(), res); err != nil {
			return err
		}
	}
	if err := attachContext(res, outputs); err != nil {
		return err
	}
	var files []artifact
	for _, o := range outputs {
		made, err := o.produce(cmd, res, deps, found)
		if err != nil {
			return err
		}
		files = append(files, made...)
	}
	if found.HasErrors() {
		return driver.ErrFailed
	}
	files, err := insertAll(files)
	if err != nil {
		found.Report(diag.New(codeGenerator, diag.Error, source.Span{}, "%v", err))
		return driver.ErrFailed
	}
	return writeAll(cmd.OutOrStdout(), files)
}

// formats holds the ways to print diagnostics, by the name --error-format
// takes.
var formats = map[string]func(w io.Writer, set *source.Set, ds []diag.Diagnostic) error{
	"human": func(w io.Writer, set *source.Set, ds []diag.Diagnostic) error {
		return render.Write(w, set, ds, render.Options{Color: render.UseColor(w)})
	},
	"json": render.WriteJSON,
	"sarif": func(w io.Writer, set *source.Set, ds []diag.Diagnostic) error {
		return render.WriteSARIF(w, set, ds, version)
	},
}
