package main

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/diag"
	"github.com/the-protobuf-project/kiln/diag/render"
	"github.com/the-protobuf-project/kiln/driver"
	"github.com/the-protobuf-project/kiln/source"
)

// compile loads the protos under paths, answers --explain, writes every
// --emit, and prints the diagnostics to stderr. Nothing is emitted when
// loading reported an error.
func compile(cmd *cobra.Command, paths []string, o options) error {
	outputs, err := parseEmits(o.emit)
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
		err = produce(cmd.OutOrStdout(), res, question, outputs, o.deps)
	}
	if rerr := report(cmd.ErrOrStderr(), res.Sources, found.All()); rerr != nil {
		return rerr
	}
	if err == nil && found.HasErrors() {
		return driver.ErrFailed // a fact reported an error while it was asked for
	}
	return err
}

// produce writes everything a successful load was asked for.
func produce(stdout io.Writer, res *driver.Result, q question, outputs []output, deps bool) error {
	if q.key != "" {
		if err := q.answer(stdout, res); err != nil {
			return err
		}
	}
	for _, out := range outputs {
		if err := out.write(stdout, res, deps); err != nil {
			return err
		}
	}
	return nil
}

// report renders ds to w, in colour when w is a terminal that wants it.
func report(w io.Writer, set *source.Set, ds []diag.Diagnostic) error {
	return render.Write(w, set, ds, render.Options{Color: render.UseColor(w)})
}
