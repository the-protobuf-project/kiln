package main

import (
	"os"
	"path/filepath"
	"regexp"
)

// The ways "kiln plugin test" builds a plugin. pluginBuild looks for them in
// this order.
const (
	buildGo    = "go"    // DIR has a go.mod
	buildCargo = "cargo" // a Cargo.toml: a Rust plugin, see pluginrust.go
	buildCMake = "cmake" // a CMakeLists.txt with add_executable(protoc-gen-NAME ...)
	buildBazel = "bazel" // a BUILD.bazel with a cc_binary named protoc-gen-NAME
)

var (
	cmakeBinary = regexp.MustCompile(`add_executable\(\s*(protoc-gen-[A-Za-z0-9_-]+)`)
	bazelBinary = regexp.MustCompile(`cc_binary\(\s*name\s*=\s*"(protoc-gen-[A-Za-z0-9_-]+)"`)
)

// pluginBuild says how to build the plugin in dir: the first of go.mod,
// Cargo.toml, a CMakeLists.txt that adds a protoc-gen-NAME and a BUILD.bazel
// with a cc_binary protoc-gen-NAME that dir has. A directory with none of
// them is a package of a Go module above it, built with go.
func pluginBuild(dir string) string {
	read := func(name string) []byte {
		data, _ := os.ReadFile(filepath.Join(dir, name))
		return data
	}
	switch {
	case fileExists(filepath.Join(dir, "go.mod")):
		return buildGo
	case fileExists(filepath.Join(dir, "Cargo.toml")):
		return buildCargo
	case cmakeBinary.Match(read("CMakeLists.txt")):
		return buildCMake
	case bazelBinary.Match(read("BUILD.bazel")):
		return buildBazel
	}
	return buildGo
}
