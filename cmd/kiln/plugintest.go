package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// newPluginTest returns "kiln plugin test".
func newPluginTest() *cobra.Command {
	var update bool
	cmd := &cobra.Command{
		Use:   "test [DIR]",
		Short: "Build the plugin in DIR (default: .) and check its output on its test cases",
		Long: "kiln plugin test builds the plugin in DIR and runs it through kiln on each\n" +
			"case in DIR/testdata: NAME/proto holds the protos, NAME/params the parameter\n" +
			"(optional), NAME/golden the files the plugin should write. It builds with go\n" +
			"when DIR has a go.mod, else with cargo when it has a Cargo.toml, else with\n" +
			"CMake when its CMakeLists.txt adds a protoc-gen-NAME, else with Bazel when\n" +
			"its BUILD.bazel has a cc_binary protoc-gen-NAME, else with go. It fails when\n" +
			"the output differs from the golden files, when two runs differ, or when the\n" +
			"output under protoc, where the plugin runs kiln itself, differs from the\n" +
			"output under kiln. With --update it rewrites the golden files instead.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			return testPlugin(cmd, dir, update)
		},
	}
	cmd.Flags().BoolVar(&update, "update", false, "rewrite the golden files from the output")
	return cmd
}

// testCase is one case of a plugin's testdata.
type testCase struct {
	name, protos, param, golden string
}

// testPlugin builds the plugin in dir and runs each of its cases.
func testPlugin(cmd *cobra.Command, dir string, update bool) error {
	cases, err := pluginCases(dir)
	if err != nil {
		return err
	}
	gen, err := buildPlugin(dir)
	if err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Dir(gen.Path))
	self := os.Getenv("KILN")
	if self == "" {
		if self, err = os.Executable(); err != nil {
			return err
		}
	}
	out, failed := cmd.OutOrStdout(), false
	for _, c := range cases {
		problems, err := runCase(cmd, gen, c, self, update)
		if err != nil {
			return err
		}
		switch {
		case len(problems) > 0:
			failed = true
			fmt.Fprintf(out, "FAIL  %s\n", c.name)
			for _, p := range problems {
				fmt.Fprintf(out, "      %s\n", strings.ReplaceAll(p, "\n", "\n      "))
			}
		case update:
			fmt.Fprintf(out, "ok    %s (golden files updated)\n", c.name)
		default:
			fmt.Fprintf(out, "ok    %s\n", c.name)
		}
	}
	if failed {
		return driver.ErrFailed
	}
	return nil
}

// pluginCases returns the cases under dir/testdata, in name order.
func pluginCases(dir string) ([]testCase, error) {
	root := filepath.Join(dir, "testdata")
	found, _ := filepath.Glob(filepath.Join(root, "*", "proto"))
	if len(found) == 0 {
		return nil, fmt.Errorf("%s has no test cases: each is a directory NAME/proto with the protos, beside NAME/golden", root)
	}
	var cases []testCase
	for _, protos := range found {
		caseDir := filepath.Dir(protos)
		param, err := os.ReadFile(filepath.Join(caseDir, "params"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		cases = append(cases, testCase{
			name: filepath.Base(caseDir), protos: protos,
			param: strings.TrimSpace(string(param)), golden: filepath.Join(caseDir, "golden"),
		})
	}
	return cases, nil
}

// buildPlugin builds the program in dir into a new temporary directory, and
// returns it as a generator that runs in dir. pluginBuild says how.
func buildPlugin(dir string) (protoc.Generator, error) {
	how := pluginBuild(dir)
	if how == buildCargo {
		return buildRust(dir)
	}
	name := filepath.Base(modulePath(dir))
	if name == "." || name == "/" {
		abs, _ := filepath.Abs(dir)
		name = filepath.Base(abs)
	}
	tmp, err := os.MkdirTemp("", "kiln-plugin-test-")
	if err != nil {
		return protoc.Generator{}, err
	}
	if how == buildCMake || how == buildBazel {
		gen, err := buildCPlugin(dir, tmp, how) // see pluginc.go
		if err != nil {
			os.RemoveAll(tmp)
		}
		return gen, err
	}
	bin := filepath.Join(tmp, name)
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = dir
	if said, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(tmp)
		return protoc.Generator{}, fmt.Errorf("go build in %s failed (%v):\n%s", dir, err, said)
	}
	return protoc.Generator{Name: strings.TrimPrefix(name, "protoc-gen-"), Path: bin, Dir: dir}, nil
}

// modulePath returns the module path in dir/go.mod, or "".
func modulePath(dir string) string {
	data, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	return ""
}

// compileCase compiles the protos of c as kiln does before it runs a
// plugin, with kiln.yaml of the plugin's directory when it has one. Errors
// are printed to w.
func compileCase(cmd *cobra.Command, dir string, c testCase, w io.Writer) (*driver.Result, error) {
	opts := driver.Options{Inputs: []string{c.protos}}
	if config := filepath.Join(dir, "kiln.yaml"); fileExists(config) {
		opts.Config = config
	}
	var found diag.Collector
	res, err := driver.Load(cmd.Context(), opts, &found)
	if err == nil && found.HasErrors() {
		err = driver.ErrFailed
	}
	if err != nil && res != nil {
		var errs []diag.Diagnostic
		for _, d := range found.All() {
			if d.Severity == diag.Error {
				errs = append(errs, d)
			}
		}
		formats["human"](w, res.Sources, errs)
	}
	return res, err
}

// fileExists reports whether path is a file.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
