package repocheck

import (
	"fmt"
	"strings"
)

// layers is the import order of the repository. A package may import a
// package in a lower layer, or one of its own family: compiler/ir/text may
// import compiler/ir. A prefix covers its subpackages unless a longer
// prefix names them.
//
// The stages of the compiler live under compiler/. What sits beside it is
// for people outside the compiler: the binary, and running plugins.
//
// A new package must be added here before it will pass.
var layers = map[string]int{
	"abi":                  0,  // the plugin contract and helpers, a module of its own; see abi.go
	"internal":             0,  // helpers that depend on nothing else in the module
	"compiler/source":      0,  // files, positions, spans
	"compiler/diag":        1,  // diagnostics, suggestions, edits, sinks
	"compiler/ir":          2,  // L1 node storage, refs, text form
	"compiler/fact":        3,  // fact keys and the fact table
	"compiler/pass":        3,  // pass interface and manager
	"compiler/aip":         4,  // standard fact catalogue, classification, patterns
	"compiler/config":      4,  // kiln.yaml loader and selectors
	"compiler/overlay":     4,  // overlay rules into the fact table
	"compiler/fact/export": 4,  // facts as JSON, for programs outside kiln
	"compiler/frontend":    5,  // sources to descriptors
	"compiler/ir/build":    5,  // descriptors to L1
	"compiler/diag/render": 5,  // terminal, JSON, SARIF
	"compiler/snapshot":    5,  // earlier versions of the inputs, from git
	"compiler/compat":      5,  // what a new version breaks
	"compiler/lint":        5,  // rule driver, native rules, upstream adapter
	"compiler/fix":         5,  // checked fixer
	"plugin":               6,  // runs generators, which are programs outside kiln
	"":                     7,  // the root package, which is empty
	"compiler/driver":      8,  // the build scheduler
	"compiler/lsp":         9,  // the language server, over the driver
	"cmd":                  10, // the binaries

	// OpenAPI documents become L1 at once. What they use of protobuf is built
	// from descriptors, so this is above ir/build.
	"compiler/frontend/openapi": 6,
	"compiler/frontend/graphql": 6,
	// What the front ends above share that have no descriptors.
	"compiler/frontend/lower": 5,
}

// layerOf returns the layer of the package at dir, a path from the module
// root, and whether the table covers it.
func layerOf(dir string) (int, bool) {
	for p := dir; p != ""; {
		if l, ok := layers[p]; ok {
			return l, true
		}
		i := strings.LastIndex(p, "/")
		if i < 0 {
			return 0, false
		}
		p = p[:i]
	}
	return layers[""], dir == ""
}

// importProblem returns why the package at from may not import the package
// at to, or "" when it may.
func importProblem(from, to string) string {
	if msg := abiProblem(from, to); msg != "" {
		return msg
	}
	lf, okFrom := layerOf(from)
	lt, okTo := layerOf(to)
	if !okFrom || !okTo {
		return "" // reported once for the package as a "layer" problem
	}
	if lt < lf || (lt == lf && family(from) == family(to)) {
		return ""
	}
	return fmt.Sprintf("%s (layer %d) may not import %s (layer %d)", name(from), lf, name(to), lt)
}

// family returns the part of dir that names its family: the stage for a
// package under compiler/, the first path element for any other.
func family(dir string) string {
	if stage, ok := strings.CutPrefix(dir, "compiler/"); ok {
		first, _, _ := strings.Cut(stage, "/")
		return "compiler/" + first
	}
	first, _, _ := strings.Cut(dir, "/")
	return first
}

// name returns dir, or "the root package" for the empty path.
func name(dir string) string {
	if dir == "" {
		return "the root package"
	}
	return dir
}
