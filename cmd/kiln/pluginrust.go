package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// buildRust builds the Rust plugin in dir with cargo, copies the program to a
// new temporary directory, and returns it as a generator that runs in dir.
// cargo keeps its own target directory, so a second build is quick.
func buildRust(dir string) (protoc.Generator, error) {
	build := exec.Command("cargo", "build", "--quiet", "--message-format=json-render-diagnostics")
	build.Dir = dir
	var stdout, stderr bytes.Buffer
	build.Stdout, build.Stderr = &stdout, &stderr
	if err := build.Run(); err != nil {
		return protoc.Generator{}, fmt.Errorf("cargo build in %s failed (%v):\n%s", dir, err, stderr.String())
	}
	name, program, err := cargoProgram(&stdout)
	if err != nil {
		return protoc.Generator{}, fmt.Errorf("cargo build in %s: %v", dir, err)
	}
	tmp, err := os.MkdirTemp("", "kiln-plugin-test-")
	if err != nil {
		return protoc.Generator{}, err
	}
	bin := filepath.Join(tmp, filepath.Base(program))
	if err := copyProgram(program, bin); err != nil {
		os.RemoveAll(tmp)
		return protoc.Generator{}, err
	}
	return protoc.Generator{Name: strings.TrimPrefix(name, "protoc-gen-"), Path: bin, Dir: dir}, nil
}

// cargoProgram reads cargo's JSON messages and returns the program it built:
// the one called protoc-gen-NAME, or else the only one.
func cargoProgram(r io.Reader) (name, path string, err error) {
	type artifact struct {
		Reason     string `json:"reason"`
		Executable string `json:"executable"`
		Target     struct {
			Name string `json:"name"`
		} `json:"target"`
	}
	var found []artifact
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		var a artifact
		if json.Unmarshal(lines.Bytes(), &a) == nil && a.Reason == "compiler-artifact" && a.Executable != "" {
			found = append(found, a)
		}
	}
	for _, a := range found {
		if strings.HasPrefix(a.Target.Name, "protoc-gen-") {
			return a.Target.Name, a.Executable, nil
		}
	}
	if len(found) == 1 {
		return found[0].Target.Name, found[0].Executable, nil
	}
	return "", "", fmt.Errorf("it built %d programs and none is called protoc-gen-NAME", len(found))
}

// copyProgram copies the program at from to to.
func copyProgram(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o755)
}
