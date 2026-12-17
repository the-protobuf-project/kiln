package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPluginBuild checks how "kiln plugin test" picks the build of a plugin,
// one case for each build and for the order between them.
func TestPluginBuild(t *testing.T) {
	const (
		goMod = "module example.com/protoc-gen-x\n"
		cargo = "[package]\nname = \"protoc-gen-x\"\n"
		cmake = "add_executable(protoc-gen-x src/main.c)\n"
		bazel = "cc_binary(\n    name = \"protoc-gen-x\",\n)\n"
	)
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"go.mod", map[string]string{"go.mod": goMod}, buildGo},
		{"Cargo.toml", map[string]string{"Cargo.toml": cargo}, buildCargo},
		{"CMakeLists.txt", map[string]string{"CMakeLists.txt": cmake}, buildCMake},
		{"BUILD.bazel cc_binary", map[string]string{"BUILD.bazel": bazel}, buildBazel},
		{"nothing: a package of a Go module", nil, buildGo},
		{"go.mod before Cargo.toml", map[string]string{"go.mod": goMod, "Cargo.toml": cargo}, buildGo},
		{"go.mod before CMake", map[string]string{"go.mod": goMod, "CMakeLists.txt": cmake}, buildGo},
		{"Cargo.toml before CMake", map[string]string{"Cargo.toml": cargo, "CMakeLists.txt": cmake}, buildCargo},
		{"CMake before Bazel", map[string]string{"CMakeLists.txt": cmake, "BUILD.bazel": bazel}, buildCMake},
		{"a CMakeLists.txt without a plugin", map[string]string{"CMakeLists.txt": "project(x C)\n", "BUILD.bazel": bazel}, buildBazel},
		{"a BUILD.bazel without a cc_binary plugin", map[string]string{"BUILD.bazel": "go_binary(name = \"protoc-gen-x\")\n"}, buildGo},
	} {
		dir := t.TempDir()
		for name, text := range c.files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := pluginBuild(dir); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
