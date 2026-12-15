package repocheck

import (
	"fmt"
	"strings"
)

// layers is the import order of the repository. A package may import a
// package in a lower layer, or one in its own layer that shares its first
// path element (ir/text may import ir). A prefix covers its subpackages
// unless a longer prefix names them.
//
// A new top-level package must be added here before it will pass.
var layers = map[string]int{
	"internal":    0, // helpers that depend on nothing else in the module
	"source":      0, // files, positions, spans
	"diag":        1, // diagnostics, suggestions, edits, sinks
	"ir":          2, // L1 node storage, refs, text form
	"fact":        3, // fact keys and the fact table
	"pass":        3, // pass interface and manager
	"aip":         4, // standard fact catalogue, classification, patterns
	"config":      4, // kiln.yaml loader and selectors
	"overlay":     4, // overlay rules into the fact table
	"frontend":    5, // sources to descriptors
	"ir/build":    5, // descriptors to L1
	"diag/render": 5, // terminal, JSON, SARIF
	"lint":        5, // rule driver, native rules, upstream adapter
	"fix":         5, // checked fixer
	"dialect":     5, // L2 dialects
	"code":        5, // L3 code model
	"backend":     5, // target descriptions and printers
	"plugin":      6, // SDK runtime, external protocol, protoc shim
	"":            7, // the root package: the names a plugin author needs
	"driver":      8, // the build scheduler
	"cmd":         9, // the binaries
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
	return layers[""], true
}

// importProblem returns why the package at from may not import the package
// at to, or "" when it may.
func importProblem(from, to string) string {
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

// family returns the first path element of dir.
func family(dir string) string {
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
