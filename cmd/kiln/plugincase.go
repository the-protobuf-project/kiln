package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// fallbackHint says why a plugin can write one thing under kiln and another
// under protoc, and what to do about it.
const fallbackHint = "Under protoc and buf the plugin gets the graph and the facts by running kiln on\n" +
	"the request's descriptors, which have no source text: the graph has no spans,\n" +
	"facts have no \"at\", and files that are only imported have no comments.\n" +
	"Output that uses them differs between the two; see docs/plugins.md."

// runCase runs the plugin gen on c: twice under kiln, and once as protoc
// would run it, with kiln at self. It returns what is wrong; the error is
// for what stops the test itself.
func runCase(cmd *cobra.Command, gen protoc.Generator, c testCase, self string, update bool) ([]string, error) {
	stderr := cmd.ErrOrStderr()
	res, err := compileCase(cmd, gen.Dir, c, stderr)
	if err != nil {
		return []string{"the protos in " + c.protos + " do not compile"}, nil
	}
	if len(res.Descriptors) == 0 {
		return []string{"there is no .proto file in " + c.protos + ", so the plugin has nothing to generate"}, nil
	}
	// The Context names no version, so that a header that names the
	// compiler is the same under kiln and protoc, and golden files do not
	// change with kiln's version. See plugin.Gen.Compiler in abi/go.
	ctx, err := protoc.NewContext("", res.Facts)
	if err != nil {
		return nil, err
	}
	gen.Param, gen.Context = c.param, ctx
	run := func(g protoc.Generator) (map[string]string, error) {
		files, err := g.Run(cmd.Context(), res.Descriptors, stderr)
		if err == nil {
			if files, err = protoc.Merge(files); err != nil {
				err = fmt.Errorf("protoc-gen-%s %w", g.Name, err)
			}
		}
		out := map[string]string{}
		for _, f := range files {
			out[f.Name] = string(f.Content)
		}
		return out, err
	}
	first, err := run(gen)
	if err != nil {
		return []string{err.Error()}, nil
	}
	var problems []string
	if update {
		if err := writeGolden(c.golden, first); err != nil {
			return nil, err
		}
	} else {
		problems = append(problems, compareFiles(readGolden(c.golden), first, "the golden file", "the output",
			"Run \"kiln plugin test --update\" if the output is right.")...)
	}
	second, err := run(gen)
	if err != nil {
		return append(problems, "second run: "+err.Error()), nil
	}
	problems = append(problems, compareFiles(first, second, "the first run", "the second",
		"The same input must give the same output. Most often a map is written in range order; sort its keys.")...)
	gen.Context, gen.Env = nil, []string{"KILN=" + self}
	fallback, err := run(gen)
	if err != nil {
		return append(problems, "under protoc: "+err.Error()), nil
	}
	return append(problems, compareFiles(first, fallback, "kiln", "protoc", fallbackHint)...), nil
}

// compareFiles says how got differs from want, file by file, naming them by
// a and b, and adds hint when they differ.
func compareFiles(want, got map[string]string, a, b, hint string) []string {
	var out []string
	for _, name := range keys(want, got) {
		w, inWant := want[name]
		g, inGot := got[name]
		switch {
		case !inGot:
			out = append(out, fmt.Sprintf("%s: in %s, not in %s", name, a, b))
		case !inWant:
			out = append(out, fmt.Sprintf("%s: in %s, not in %s", name, b, a))
		case w != g:
			out = append(out, fmt.Sprintf("%s differs, %s", name, lineDiff(w, g, a, b)))
		}
	}
	if len(out) > 0 {
		out = append(out, hint)
	}
	return out
}

// lineDiff shows the first line where want and got differ, which must not
// be equal.
func lineDiff(want, got, a, b string) string {
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	at := func(lines []string, i int) string {
		if i < len(lines) {
			return lines[i]
		}
		return "<end of file>"
	}
	i := 0
	for at(wl, i) == at(gl, i) {
		i++
	}
	return fmt.Sprintf("at line %d:\n  %s: %q\n  %s: %q", i+1, a, at(wl, i), b, at(gl, i))
}

// keys returns the names in both maps, sorted.
func keys(maps ...map[string]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range maps {
		for k := range m {
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	sort.Strings(out)
	return out
}

// readGolden returns the files under dir by slash-separated path; none when
// dir is missing.
func readGolden(dir string) map[string]string {
	out := map[string]string{}
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(dir, path)
			out[filepath.ToSlash(rel)] = string(data)
		}
		return nil
	})
	return out
}

// writeGolden makes dir hold exactly files.
func writeGolden(dir string, files map[string]string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}
