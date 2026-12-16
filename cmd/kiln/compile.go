package main

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/diag/render"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// compile loads the protos under paths, answers --explain, writes every
// --emit, and prints the diagnostics to stderr. Nothing is emitted when
// loading reported an error.
func compile(cmd *cobra.Command, paths []string, o options) error {
	outputs, err := parseEmits(o.emit, o.codegen)
	if err != nil {
		return err
	}
	question, err := parseQuestion(o.explain)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var found diag.Collector
	res, err := driver.Load(cmd.Context(), driver.Options{
		Inputs: paths, ImportPaths: o.includes, Config: o.config, Edition: o.edition,
	}, &found)
	if err == nil {
		err = produceAll(cmd, res, question, outputs, o.deps, &found)
	}
	if rerr := report(cmd.ErrOrStderr(), res.Sources, found.All()); rerr != nil {
		return rerr
	}
	if err == nil && found.HasErrors() {
		return driver.ErrFailed // a fact reported an error while it was asked for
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
	var files []artifact
	for _, o := range outputs {
		made, err := o.produce(cmd, res, deps, found)
		if err != nil {
			return err
		}
		files = append(files, made...)
	}
	if found.HasErrors() {
		return driver.ErrFailed // a fact reported an error while it was asked for
	}
	return writeAll(cmd.OutOrStdout(), files)
}

// report renders ds to w, in colour when w is a terminal that wants it.
func report(w io.Writer, set *source.Set, ds []diag.Diagnostic) error {
	return render.Write(w, set, ds, render.Options{Color: render.UseColor(w)})
}
