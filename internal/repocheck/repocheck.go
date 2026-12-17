// Package repocheck enforces the rules every file in this repository follows.
//
// The rules are checked by a test, not by review:
//
//   - a Go file has at most MaxLines lines;
//   - a package directory is at most MaxDepth levels below the root;
//   - every package has a package comment;
//   - every exported name has a doc comment;
//   - a package imports only packages in a lower layer (see layers.go);
//   - nothing under abi imports or requires the kiln module (see abi.go);
//   - the rules for Rust (see rust.go);
//   - the C of abi/c follows like rules (see cfile.go).
//
// abi/go is a Go module of its own, and is checked with the rest, as is the
// Rust crate in abi/rust.
//
// Generated files are exempt from the length and comment rules. Test files
// are exempt from the comment rules, as they are in Go itself.
package repocheck

import (
	"fmt"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// MaxLines is the most lines a Go file may have.
	MaxLines = 200
	// MaxDepth is the most directory levels a package may sit below the root.
	MaxDepth = 3
)

// Problem is one broken rule at one place.
type Problem struct {
	// Path is relative to the repository root and uses forward slashes.
	Path string
	// Line is 1-based, or 0 when the problem is about the whole file.
	Line int
	// Rule names the rule: "file-length", "depth", "package-comment",
	// "doc-comment", "import-layer", "layer", "abi-license", "missing-docs",
	// "crate-spec" or "parse".
	Rule    string
	Message string
}

// String formats p as "path:line: rule: message".
func (p Problem) String() string {
	if p.Line == 0 {
		return fmt.Sprintf("%s: %s: %s", p.Path, p.Rule, p.Message)
	}
	return fmt.Sprintf("%s:%d: %s: %s", p.Path, p.Line, p.Rule, p.Message)
}

// checker holds the state of one Check call.
type checker struct {
	root     string
	module   string
	fset     *token.FileSet
	problems []Problem
	// pkgs maps a package directory to what is known about it.
	pkgs map[string]*pkgInfo
}

// pkgInfo records whether a package directory has a package comment.
type pkgInfo struct {
	first  string // first non-test file seen, for reporting
	hasDoc bool
}

// Check walks the module rooted at root and returns every problem it finds,
// sorted by path and line. The error is for failures to read the tree, not
// for broken rules.
func Check(root string) ([]Problem, error) {
	module, err := moduleName(root)
	if err != nil {
		return nil, err
	}
	c := &checker{root: root, module: module, fset: token.NewFileSet(), pkgs: map[string]*pkgInfo{}}
	if err := filepath.WalkDir(root, c.visit); err != nil {
		return nil, err
	}
	if err := c.abiModules(); err != nil {
		return nil, err
	}
	if err := c.crateSpecs(); err != nil {
		return nil, err
	}
	c.packageProblems()
	sort.SliceStable(c.problems, func(i, j int) bool {
		a, b := c.problems[i], c.problems[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Line < b.Line
	})
	return c.problems, nil
}

// visit is the filepath.WalkDir callback. It skips hidden, vendored and
// testdata directories, and what Cargo builds, and checks every Go file, Rust
// file and Cargo.toml.
func (c *checker) visit(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	name := d.Name()
	if d.IsDir() {
		hidden := strings.HasPrefix(name, ".") && path != c.root
		if hidden || name == "testdata" || name == "vendor" || name == "node_modules" || name == "target" {
			return filepath.SkipDir
		}
		return nil
	}
	rel, err := filepath.Rel(c.root, path)
	if err != nil {
		return err
	}
	switch {
	case strings.HasSuffix(name, ".go"):
		return c.file(path, filepath.ToSlash(rel))
	case strings.HasSuffix(name, ".rs"):
		return c.rustFile(path, filepath.ToSlash(rel))
	case name == "Cargo.toml":
		return c.cargoManifest(path, filepath.ToSlash(rel))
	case isC(name):
		return c.cFile(path, filepath.ToSlash(rel)) // see cfile.go
	}
	return nil
}

// add records a problem.
func (c *checker) add(path string, line int, rule, format string, args ...any) {
	c.problems = append(c.problems, Problem{Path: path, Line: line, Rule: rule, Message: fmt.Sprintf(format, args...)})
}

// packageProblems reports the rules that apply to a package as a whole:
// its depth, its package comment and its place in the layer table.
func (c *checker) packageProblems() {
	for dir, p := range c.pkgs {
		if dir != "" && strings.Count(dir, "/")+1 > MaxDepth {
			c.add(p.first, 0, "depth", "package is %d levels below the root; the limit is %d", strings.Count(dir, "/")+1, MaxDepth)
		}
		if !p.hasDoc {
			c.add(p.first, 0, "package-comment", "package has no package comment")
		}
		if _, ok := layerOf(dir); !ok {
			c.add(p.first, 0, "layer", "package %q has no layer; add it to internal/repocheck/layers.go", dir)
		}
	}
}

// moduleName reads the module path from root/go.mod.
func moduleName(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(rest), nil
		}
	}
	return "", fmt.Errorf("%s: no module line", filepath.Join(root, "go.mod"))
}
