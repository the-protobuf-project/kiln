package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/abi/go/scaffold"
)

// newPlugin returns "kiln plugin", the tools for writing a plugin: "new"
// starts one, "test" checks one. Neither is a compile, so they are not flags.
// A directory called plugin is ./plugin. It is returned under a command
// "kiln" that does nothing else, so that help names "kiln plugin"; run it
// with the "plugin" argument kept.
func newPlugin() *cobra.Command {
	top := &cobra.Command{Use: "kiln", SilenceUsage: true, SilenceErrors: true}
	top.CompletionOptions.DisableDefaultCmd = true
	cmd := &cobra.Command{
		Use:   "plugin",
		Short: "Start a plugin in Go, Rust or C, or test one",
		Long: "kiln plugin new writes a new Go, Rust or C plugin that uses kiln's API graph and facts;\n" +
			"kiln plugin test builds a plugin and checks its output. See docs/plugins.md.\n" +
			"A directory called plugin is ./plugin.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("kiln plugin knows new and test, not %q", args[0])
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newPluginNew(), newPluginTest())
	top.AddCommand(cmd)
	return top
}

// newPluginNew returns "kiln plugin new".
func newPluginNew() *cobra.Command {
	var o scaffold.Options
	cmd := &cobra.Command{
		Use:   "new NAME [DIR]",
		Short: "Write a new plugin, protoc-gen-NAME, into DIR (default: protoc-gen-NAME)",
		Long: "kiln plugin new writes a plugin protoc-gen-NAME, in Go, Rust (--lang=rust) or\n" +
			"C (--lang=c), that builds and passes \"kiln plugin test\" at once: a main, an\n" +
			"example generator, its test, test protos in proto2, proto3 and editions 2023\n" +
			"and 2024 with their output, a go.mod, a Cargo.toml or CMake and Bazel files,\n" +
			"CI and a README. For Go it then runs \"go mod tidy\" there. The files come\n" +
			"from kiln's abi/ and are under the Apache License.",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			o.Name = strings.TrimPrefix(args[0], "protoc-gen-")
			dir := "protoc-gen-" + o.Name
			if len(args) == 2 {
				dir = args[1]
			}
			return newPluginFiles(cmd, dir, o)
		},
	}
	f := cmd.Flags()
	f.StringVar(&o.Lang, "lang", scaffold.Go, "the language of the plugin: go, rust or c (CMake and Bazel, on kiln's C library)")
	f.StringVar(&o.Module, "module", "", "the plugin's module path, or a Rust plugin's repository, which the header names (default: example.com/protoc-gen-NAME)")
	f.StringVar(&o.ABIDir, "abi", "", "use the abi/go (go, c) or abi/rust (rust) in this directory, such as a checkout of kiln's")
	return cmd
}

// newPluginFiles writes the plugin o into dir, which must be empty or
// missing, and tidies the go.mod of a Go plugin.
func newPluginFiles(cmd *cobra.Command, dir string, o scaffold.Options) error {
	if err := abiOptions(&o); err != nil {
		return err
	}
	files, err := scaffold.Files(o)
	if err != nil {
		return err
	}
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s is not empty; give a new directory", dir)
	}
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	out := cmd.OutOrStdout()
	if o.Lang == scaffold.Go {
		tidy := exec.Command("go", "mod", "tidy")
		tidy.Dir = dir
		if said, err := tidy.CombinedOutput(); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "kiln: \"go mod tidy\" failed in %s; run it there before building (%v):\n%s", dir, err, said)
		}
	}
	fmt.Fprintf(out, "wrote protoc-gen-%s in %s\nnext: cd %s && kiln plugin test\n", o.Name, dir, dir)
	return nil
}

// abiOptions says which abi/go, kiln-abi crate or C library the plugin
// requires, and which kiln its CI installs. A release of kiln asks for the
// abi of the same version. A kiln built from source knows no version, and
// needs --abi. A C plugin's --abi is the abi/go of a checkout, as a Go
// plugin's is; the C library is beside it.
func abiOptions(o *scaffold.Options) error {
	if o.Lang != scaffold.Go && o.Lang != scaffold.Rust && o.Lang != scaffold.C {
		return fmt.Errorf("--lang=%s: a plugin is written in go, rust or c", o.Lang)
	}
	release := !strings.Contains(version, "-")
	o.KilnVersion = "main"
	if release {
		o.KilnVersion = "v" + strings.TrimPrefix(version, "v")
	}
	what, file, line := "abi/go", "go.mod", "module "+scaffold.Module+"\n"
	if o.Lang == scaffold.Rust {
		what, file, line = "abi/rust", "Cargo.toml", "name = \""+scaffold.Crate+"\"\n"
	}
	if o.ABIDir == "" {
		if !release {
			return fmt.Errorf("this kiln (%s) was built from source and cannot name a released %s: give --abi=DIR, the %s directory of its checkout", version, what, what)
		}
		o.ABIVersion = o.KilnVersion
		return nil
	}
	dir, err := filepath.Abs(o.ABIDir)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil || !strings.Contains(string(data), line) {
		return fmt.Errorf("--abi=%s: no %s of %s there", o.ABIDir, file, what)
	}
	o.ABIDir, o.ABIVersion = filepath.ToSlash(dir), "v0.0.0"
	return nil
}
