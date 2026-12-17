package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// names holds what this kiln has, for TestClaudeReference.
type names struct {
	// flags maps a command ("" for kiln, "lsp", "plugin new", "plugin
	// test") to its flags, as "--name" and "-x".
	flags map[string]map[string]bool
	// values maps a flag to the values it takes.
	values map[string][]string
	// codes holds every diagnostic code and every lint rule.
	codes map[string]bool
	// diagnostics holds the codes that are not lint rules.
	diagnostics map[string]bool
	// facts holds the fact keys.
	facts map[string]bool
}

// knownNames asks this kiln what it has.
func knownNames(t *testing.T) *names {
	t.Helper()
	plugin := newPlugin()
	k := &names{
		flags: map[string]map[string]bool{"": flagsOf(newRoot()), "lsp": flagsOf(newLSP())},
		values: map[string][]string{
			"--emit": emitKinds(),
			"--fix":  {fixSafe, fixUnsafe},
		},
		codes:       map[string]bool{},
		diagnostics: diagnosticCodes(t),
		facts:       map[string]bool{},
	}
	for _, sub := range []string{"new", "test"} {
		cmd, _, err := plugin.Find([]string{"plugin", sub})
		if err != nil || cmd.Name() != sub {
			t.Fatalf("kiln plugin has no %s: %v", sub, err)
		}
		k.flags["plugin "+sub] = flagsOf(cmd)
	}
	err := printInfo(io.Discard, "?")
	k.values["--print"] = knows(t, err.Error(), "it knows: ")
	_, _, errs := kiln("--error-format=?")
	k.values["--error-format"] = knows(t, errs, "it knows: ")
	_, _, errs = kiln("plugin", "new", "x", filepath.Join(t.TempDir(), "x"), "--lang=?")
	k.values["--lang"] = knows(t, errs, "written in ")
	for code := range k.diagnostics {
		k.codes[code] = true
	}
	for _, r := range driver.LintRules() {
		k.codes[r.Code] = true
	}
	for _, key := range driver.FactKeys() {
		k.facts[key] = true
	}
	return k
}

// usageFlag matches a flag in the usage text of a command.
var usageFlag = regexp.MustCompile(`(?m)^\s+(?:-(\w), )?--([\w-]+)`)

// flagsOf returns the flags of cmd, with help.
func flagsOf(cmd *cobra.Command) map[string]bool {
	cmd.InitDefaultHelpFlag()
	out := map[string]bool{}
	for _, m := range usageFlag.FindAllStringSubmatch(cmd.Flags().FlagUsages(), -1) {
		if m[1] != "" {
			out["-"+m[1]] = true
		}
		out["--"+m[2]] = true
	}
	return out
}

// knows reads the list of values that a message of kiln gives after lead,
// such as "it knows: human, json, sarif" or "written in go, rust or c".
func knows(t *testing.T, message, lead string) []string {
	t.Helper()
	_, list, ok := strings.Cut(message, lead)
	if !ok {
		t.Fatalf("kiln no longer says %q in %q", lead, message)
	}
	list, _, _ = strings.Cut(strings.TrimSpace(list), "\n")
	return strings.Split(strings.ReplaceAll(list, " or ", ", "), ", ")
}

// codeConst matches the name of a constant that holds a diagnostic code.
var codeConst = regexp.MustCompile(`^[Cc]ode[A-Z]\w*$`)

// diagnosticCodes returns every diagnostic code that kiln's Go code declares
// as a constant named Code..., such as proto::syntax. Lint rules of Google's
// linter are not constants; driver.LintRules has them.
func diagnosticCodes(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	fset := token.NewFileSet()
	for _, root := range []string{"../../compiler", "../../plugin", "."} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				spec, ok := n.(*ast.ValueSpec)
				if !ok {
					return true
				}
				for i, name := range spec.Names {
					if i >= len(spec.Values) || !codeConst.MatchString(name.Name) {
						continue
					}
					lit, ok := spec.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					if v, err := strconv.Unquote(lit.Value); err == nil && strings.Contains(v, "::") && !strings.HasSuffix(v, "::") {
						out[v] = true
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(out) < 50 {
		t.Fatalf("found only %d diagnostic codes in the Go code; the scan is broken", len(out))
	}
	return out
}

// knowsCode reports whether code is a diagnostic code, a lint rule, or a
// group of them such as core::0131 or kiln::breaking.
func (k *names) knowsCode(code string) bool {
	if k.codes[code] {
		return true
	}
	for c := range k.codes {
		if strings.HasPrefix(c, code+"::") {
			return true
		}
	}
	return false
}
