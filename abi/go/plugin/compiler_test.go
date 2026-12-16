// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// compilerOf returns what Compiler says of a request.
func compilerOf(t *testing.T, in []byte) string {
	t.Helper()
	var got string
	serve(t, Options{}, in, func(g *Gen) error { got = g.Compiler(); return nil })
	return got
}

func TestCompiler(t *testing.T) {
	t.Setenv(KilnEnv, "no-kiln-is-run")
	if got := compilerOf(t, request(t, canned("0.4.0"))); got != "kiln v0.4.0" {
		t.Errorf("under kiln: %q", got)
	}
	if got := compilerOf(t, request(t, canned(""))); got != "" {
		t.Errorf("under kiln with no version, as in tests: %q", got)
	}
	if got := compilerOf(t, request(t, nil)); got != "" {
		t.Errorf("with no version: %q", got)
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(request(t, nil), req); err != nil {
		t.Fatal(err)
	}
	req.CompilerVersion = &pluginpb.Version{Major: proto.Int32(6), Minor: proto.Int32(31), Patch: proto.Int32(1), Suffix: proto.String("rc1")}
	data, _ := proto.Marshal(req)
	if got := compilerOf(t, data); got != "protoc v6.31.1-rc1" {
		t.Errorf("under protoc: %q", got)
	}
}
