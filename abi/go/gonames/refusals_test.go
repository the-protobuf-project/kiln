// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
)

// refused are parameters that protoc-gen-go refuses on the shared request,
// whose file tricky/v1/ext.proto has no go_package.
var refused = []string{
	"",
	"Mtricky/v1/ext.proto=ext",
	"Mtricky/v1/ext.proto=a/b,paths=nowhere",
	"Mtricky/v1/ext.proto=a/b,paths",
	"Mtricky/v1/ext.proto=a/b,module=a,paths=source_relative",
	"Mtricky/v1/ext.proto=a/b,annotate_code=yes",
	"Mtricky/v1/ext.proto=a/b,default_api_level=OPAQUE",
	"Mtricky/v1/ext.proto=a/b,default_api_level",
	"Mtricky/v1/ext.proto=a/b,apilevelMtricky/v1/ext.proto=open",
}

// accepted are parameters close to those, which protoc-gen-go takes.
var accepted = []string{
	"Mtricky/v1/ext.proto=a/b,annotate_code",
	"Mtricky/v1/ext.proto=a/b,annotate_code=false,default_api_level=API_HYBRID",
	"Mtricky/v1/ext.proto=a/b,apilevelMnot/there.proto=API_OPAQUE,,paths=import",
}

// refusal returns what gonames and protogen say to the shared request with
// the parameter: "" when they accept it.
func refusal(t *testing.T, param string) (ours, theirs string) {
	t.Helper()
	req := request(t)
	req.Parameter = proto.String(param)
	if _, err := New(req); err != nil {
		ours = err.Error()
	}
	if _, err := (protogen.Options{}).New(req); err != nil {
		theirs = err.Error()
	}
	return ours, theirs
}

// TestRefusals checks that New refuses what protoc-gen-go refuses, in its
// words, and keeps those words in refusals.json for a port to compare with.
func TestRefusals(t *testing.T) {
	want := map[string]string{}
	for _, param := range refused {
		ours, theirs := refusal(t, param)
		if theirs == "" || ours != theirs {
			t.Errorf("%q:\n  gonames: %q\n  protogen: %q", param, ours, theirs)
		}
		want[param] = theirs
	}
	for _, param := range accepted {
		if ours, theirs := refusal(t, param); ours != "" || theirs != "" {
			t.Errorf("%q is refused:\n  gonames: %q\n  protogen: %q", param, ours, theirs)
		}
	}
	data, err := json.MarshalIndent(want, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	path := filepath.Join(testdata, "refusals.json")
	if *update {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	} else if on, err := os.ReadFile(path); err != nil || string(on) != string(data) {
		t.Errorf("%s is not current (run go test ./gonames -update in abi/go): %v", path, err)
	}
}

// TestInconsistentNames checks the refusal of two package names for one
// import path. protogen names the two files in no fixed order, and gonames
// by file name, so only the start is the same.
func TestInconsistentNames(t *testing.T) {
	ours, theirs := refusal(t, "Mtricky/v1/ext.proto=example.com/tricky/v1")
	const start = `Go package "example.com/tricky/v1" has inconsistent names `
	if !strings.HasPrefix(ours, start) || !strings.HasPrefix(theirs, start) {
		t.Errorf("gonames: %q\nprotogen: %q", ours, theirs)
	}
}
