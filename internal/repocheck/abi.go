package repocheck

import (
	"os"
	"path/filepath"
	"strings"
)

// abi is the directory of the plugin contract and the helpers for plugins.
// It is under the Apache License, and the rest of the repository under the
// AGPL. A plugin imports only abi/go, so abi/go must never import a package of
// the kiln module, nor require that module in its go.mod: the AGPL would then
// reach every plugin. kiln may import abi/go.
const abi = "abi"

// inABI reports whether dir, a path from the root, is in abi.
func inABI(dir string) bool {
	return dir == abi || strings.HasPrefix(dir, abi+"/")
}

// abiProblem returns why a package at from may not import the package at to
// because of the rule above, or "".
func abiProblem(from, to string) string {
	if inABI(from) && !inABI(to) {
		return name(from) + " is under the Apache License and may not import " + name(to) + " of the kiln module, which is under the AGPL"
	}
	return ""
}

// abiModules reports every go.mod under abi that requires the kiln module.
func (c *checker) abiModules() error {
	return filepath.WalkDir(filepath.Join(c.root, abi), func(path string, d os.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || d.Name() != "go.mod" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(c.root, path)
		for i, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "require "))
			if len(fields) > 0 && fields[0] == c.module {
				c.add(filepath.ToSlash(rel), i+1, "abi-license", "requires %s, which is under the AGPL", c.module)
			}
		}
		return nil
	})
}
