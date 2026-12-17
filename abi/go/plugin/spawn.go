// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// askKiln runs "kiln --emit=plugin-context -" in the working directory, so
// that kiln.yaml there applies, with the descriptor set set on stdin, and
// returns the encoded Context that kiln writes to stdout. An older kiln,
// which cannot read stdin, is run on files instead.
func askKiln(path string, set []byte) ([]byte, error) {
	var out, said bytes.Buffer
	cmd := exec.Command(path, "--emit=plugin-context", "-")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(set), &out, &said
	if err := cmd.Run(); err != nil {
		if oldKiln(out.Bytes(), said.Bytes()) {
			return askKilnFiles(path, set)
		}
		return nil, failed(path, err, said.Bytes())
	}
	if out.Len() == 0 {
		return nil, fmt.Errorf("%s wrote no Context; it may be too old for this plugin", path)
	}
	return out.Bytes(), nil
}

// oldKiln reports whether kiln failed because it took "-" for a proto that
// is not there, as kiln did before it read stdin.
func oldKiln(out, said []byte) bool {
	return len(out) == 0 && bytes.Contains(said, []byte("error[proto::input]")) && bytes.Contains(said, []byte("--> -\n"))
}

// failed is the error when kiln fails, with what it said.
func failed(path string, err error, said []byte) error {
	return fmt.Errorf("%s could not compile the request's files (%v):\n%s", path, err, strings.TrimSpace(string(said)))
}

// askKilnFiles is askKiln for a kiln that cannot read stdin: it writes the
// set to a temporary file and has kiln write the Context to another.
func askKilnFiles(path string, set []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "kiln-plugin-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "request.binpb"), filepath.Join(dir, "context.binpb")
	if err := os.WriteFile(in, set, 0o600); err != nil {
		return nil, err
	}
	var said bytes.Buffer
	cmd := exec.Command(path, "--emit=plugin-context="+out, in)
	cmd.Stdout, cmd.Stderr = &said, &said
	if err := cmd.Run(); err != nil {
		return nil, failed(path, err, said.Bytes())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("%s wrote no Context; it may be too old for this plugin: %w", path, err)
	}
	return data, nil
}
