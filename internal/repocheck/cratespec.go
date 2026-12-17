package repocheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The kiln-abi crate is built by Cargo from abi/rust/Cargo.toml, and by Bazel
// from the crate.spec lines of abi/MODULE.bazel, which are kept apart so that
// Bazel's lockfile does not change with each release. This rule keeps the two
// lists of dependencies the same.
const (
	cargoManifestPath = "abi/rust/Cargo.toml"
	bazelModulePath   = "abi/MODULE.bazel"
)

var (
	// tomlDependency matches name = "version" and name = { ... }.
	tomlDependency = regexp.MustCompile(`^([A-Za-z0-9_-]+)\s*=\s*(?:"([^"]*)"|\{(.*)\})\s*(?:#.*)?$`)
	// tomlField matches a field of an inline table.
	tomlField = regexp.MustCompile(`([a-z-]+)\s*=\s*("[^"]*"|\[[^\]]*\]|true|false)`)
	// specBlock matches one crate.spec(...) of a MODULE.bazel.
	specBlock = regexp.MustCompile(`(?s)crate\.spec\((.*?)\n\)`)
	// starlarkField matches a field of a crate.spec.
	starlarkField = regexp.MustCompile(`(?s)(\w+) = ("[^"]*"|\[[^\]]*\]|True|False)`)
	// quoted matches a string inside a list.
	quoted = regexp.MustCompile(`"([^"]*)"`)
)

// crateSpecs reports where abi/MODULE.bazel and abi/rust/Cargo.toml differ.
// It does nothing when either is missing.
func (c *checker) crateSpecs() error {
	manifest, err1 := os.ReadFile(filepath.Join(c.root, cargoManifestPath))
	module, err2 := os.ReadFile(filepath.Join(c.root, bazelModulePath))
	if os.IsNotExist(err1) || os.IsNotExist(err2) {
		return nil
	}
	if err1 != nil {
		return err1
	}
	if err2 != nil {
		return err2
	}
	cargo, bazel := cargoDependencies(string(manifest)), bazelSpecs(string(module))
	for name, want := range cargo {
		if got, ok := bazel[name]; !ok {
			c.add(bazelModulePath, 0, "crate-spec", "has no crate.spec of %s, which %s requires", name, cargoManifestPath)
		} else if got != want {
			c.add(bazelModulePath, 0, "crate-spec", "crate.spec of %s is %s; %s has %s", name, got, cargoManifestPath, want)
		}
	}
	for name := range bazel {
		if _, ok := cargo[name]; !ok {
			c.add(bazelModulePath, 0, "crate-spec", "has a crate.spec of %s, which %s does not require", name, cargoManifestPath)
		}
	}
	return nil
}

// spec is a dependency as both files say it, in one form for comparing.
func spec(version string, defaults bool, features []string) string {
	slices.Sort(features)
	return fmt.Sprintf("version %q, default features %t, features %q", version, defaults, features)
}

// cargoDependencies reads the [dependencies] table of a Cargo.toml.
func cargoDependencies(manifest string) map[string]string {
	deps := map[string]string{}
	in := false
	for _, line := range strings.Split(manifest, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			in = line == "[dependencies]"
			continue
		}
		m := tomlDependency.FindStringSubmatch(line)
		if !in || m == nil {
			continue
		}
		version, defaults, features := m[2], true, []string{}
		for _, f := range tomlField.FindAllStringSubmatch(m[3], -1) {
			switch f[1] {
			case "version":
				version = strings.Trim(f[2], `"`)
			case "default-features":
				defaults = f[2] == "true"
			case "features":
				features = listItems(f[2])
			}
		}
		deps[m[1]] = spec(version, defaults, features)
	}
	return deps
}

// bazelSpecs reads the crate.spec calls of a MODULE.bazel.
func bazelSpecs(module string) map[string]string {
	specs := map[string]string{}
	for _, block := range specBlock.FindAllStringSubmatch(module, -1) {
		var name, version string
		defaults, features := true, []string{}
		for _, f := range starlarkField.FindAllStringSubmatch(block[1], -1) {
			switch f[1] {
			case "package":
				name = strings.Trim(f[2], `"`)
			case "version":
				version = strings.Trim(f[2], `"`)
			case "default_features":
				defaults = f[2] == "True"
			case "features":
				features = listItems(f[2])
			}
		}
		specs[name] = spec(version, defaults, features)
	}
	return specs
}

// strings_ returns the strings of a list such as ["a", "b"].
func listItems(list string) []string {
	out := []string{}
	for _, m := range quoted.FindAllStringSubmatch(list, -1) {
		out = append(out, m[1])
	}
	return out
}
