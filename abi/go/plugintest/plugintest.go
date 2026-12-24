// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package plugintest runs a plugin's generator in a Go test, on the request
// that kiln sends it.
//
// Request runs the kiln program on a directory of protos, as
// "kiln --emit=plugin-request" does, so the request is the one kiln makes, with
// the API graph and the facts attached. Running kiln keeps its licence off the
// plugin; importing it would not. kiln is found as the plugin finds it: KILN,
// or else PATH.
//
// Cases reads the test cases in the layout that "kiln plugin test" uses:
//
//	testdata/
//	  NAME/        one case
//	    proto/     the protos; each is a file to generate
//	    imports/   protos that those import, and that are not generated (optional)
//	    params     the parameter string, such as "lang=go" (optional)
//	    golden/    what the plugin writes for them
//
// A test of a plugin then reads:
//
//	for _, c := range plugintest.Cases(t, "testdata") {
//		t.Run(c.Name, func(t *testing.T) {
//			req := plugintest.Request(t, c.Protos, c.Param, c.Imports)
//			got := plugintest.Generate(t, plugin.Options{}, req, generate)
//			golden.Check(t, c.Golden, got)
//		})
//	}
package plugintest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// Case is one test case: protos, a parameter, and the files the plugin
// should write for them.
type Case struct {
	// Name is the case's directory name.
	Name string
	// Protos is the directory of the protos.
	Protos string
	// Param is the parameter string, from the file params, trimmed.
	Param string
	// Golden is the directory of the files the plugin should write.
	Golden string
	// Imports is the directory of the protos that the case's protos import
	// and that are not files to generate, or "" when the case has none.
	Imports string
}

// Cases returns the cases under root, in name order: every directory in it
// that has a proto directory. It fails t when there is none.
func Cases(t testing.TB, root string) []Case {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(root, "*", "proto"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no test cases in %s: each is a directory NAME/proto", root)
	}
	var out []Case
	for _, protos := range dirs {
		dir := filepath.Dir(protos)
		c := Case{Name: filepath.Base(dir), Protos: protos, Golden: filepath.Join(dir, "golden")}
		param, err := os.ReadFile(filepath.Join(dir, "params"))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		c.Param = strings.TrimSpace(string(param))
		if info, err := os.Stat(filepath.Join(dir, "imports")); err == nil && info.IsDir() {
			c.Imports = filepath.Join(dir, "imports")
		}
		out = append(out, c)
	}
	return out
}

// Request compiles the protos in dir with kiln and returns the encoded
// request that kiln sends a plugin for them, with param as its parameter.
// Every proto in dir is a file to generate. The protos in the directories
// imports can be imported and are not generated; an empty name is skipped, so
// Case.Imports can be given as it is. The Context names no version of kiln,
// as in "kiln plugin test", so golden files do not change with it. kiln runs
// in the current directory, so a kiln.yaml there applies. When kiln is not
// installed, or the protos do not compile, t fails.
func Request(t testing.TB, dir, param string, imports ...string) []byte {
	t.Helper()
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "request.binpb")
	var said bytes.Buffer
	args := []string{"--emit=plugin-request=" + out}
	for _, i := range imports {
		if i != "" {
			args = append(args, "-I", dir, "-I", i)
		}
	}
	cmd := exec.Command(kiln, append(args, dir)...)
	cmd.Stdout, cmd.Stderr = &said, &said
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s could not compile %s (%v):\n%s", kiln, dir, err, said.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("%s wrote no request; it may be too old: %v", kiln, err)
	}
	req := &pluginpb.CodeGeneratorRequest{}
	var a pluginv1.Attachment
	if err := proto.Unmarshal(data, req); err != nil {
		t.Fatal(err)
	}
	if err := proto.Unmarshal(data, &a); err != nil || a.KilnContext == nil {
		t.Fatalf("%s wrote a request with no Context: %v", kiln, err)
	}
	if param != "" {
		req.Parameter = proto.String(param)
	}
	a.KilnContext.KilnVersion = ""
	req.ProtoReflect().SetUnknown(nil)
	return append(marshal(t, req), marshal(t, &pluginv1.Attachment{KilnContext: a.KilnContext})...)
}

// Detach returns req without kiln's Context, as protoc and buf send it. A
// plugin that reads the graph then runs kiln for it.
func Detach(t testing.TB, req []byte) []byte {
	t.Helper()
	r := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(req, r); err != nil {
		t.Fatal(err)
	}
	out, err := plugin.StripContext(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Generate runs f on req as a plugin with o runs, and returns the files it
// wrote by name. An error in the response fails t, and so does a file to
// generate in an edition that o does not support, as protoc, buf and kiln
// then refuse the output.
func Generate(t testing.TB, o plugin.Options, req []byte, f func(*plugin.Gen) error) map[string]string {
	t.Helper()
	var out bytes.Buffer
	if err := o.Serve(bytes.NewReader(req), &out, f); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error != nil {
		t.Fatalf("the plugin failed: %s", resp.GetError())
	}
	if why := supports(req, resp); why != "" {
		t.Fatal(why)
	}
	files := map[string]string{}
	for _, file := range resp.GetFile() {
		files[file.GetName()] = file.GetContent()
	}
	return files
}

// marshal encodes m the same way each time.
func marshal(t testing.TB, m proto.Message) []byte {
	t.Helper()
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
