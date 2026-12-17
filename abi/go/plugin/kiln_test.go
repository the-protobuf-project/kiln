// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// fakeKiln is the environment variable that turns the test binary into a
// stand-in for kiln, which writes a Context and records its arguments.
const fakeKiln = "ABI_TEST_FAKE_KILN"

func TestMain(m *testing.M) {
	if dir := os.Getenv(fakeKiln); dir != "" {
		os.Exit(pretendKiln(dir))
	}
	os.Exit(m.Run())
}

// pretendKiln does what kiln does for --emit=plugin-context - and for
// --emit=plugin-context=FILE, with a canned Context, and keeps the input in
// dir and the arguments in dir/runs. "fail" in dir makes it fail, and "old"
// makes it fail on "-" as a kiln that cannot read stdin does.
func pretendKiln(dir string) int {
	runs, _ := os.OpenFile(filepath.Join(dir, "runs"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	runs.WriteString(strings.Join(os.Args[1:], " ") + "\n")
	runs.Close()
	if _, err := os.Stat(filepath.Join(dir, "fail")); err == nil {
		os.Stderr.WriteString("error[proto::link]: no such type\n")
		return 1
	}
	_, old := os.Stat(filepath.Join(dir, "old"))
	var data []byte
	var err error
	out, file := strings.CutPrefix(os.Args[1], "--emit=plugin-context=")
	switch {
	case file:
		data, err = os.ReadFile(os.Args[2])
	case os.Args[2] == "-" && old == nil:
		os.Stderr.WriteString("error[proto::input]: cannot read input: no such file or directory\n --> -\n\n1 error\n")
		return 1
	default:
		data, err = io.ReadAll(os.Stdin)
	}
	if err != nil || os.WriteFile(filepath.Join(dir, "input.binpb"), data, 0o644) != nil {
		return 2
	}
	c, _ := proto.Marshal(canned("fallback"))
	if !file {
		_, err = os.Stdout.Write(c)
	} else {
		err = os.WriteFile(out, c, 0o644)
	}
	if err != nil {
		return 2
	}
	return 0
}

// fake makes the test binary the kiln to run, with the cache off, and
// returns the directory it keeps what it was given in.
func fake(t *testing.T) string {
	dir := t.TempDir()
	t.Setenv(KilnEnv, os.Args[0])
	t.Setenv(fakeKiln, dir)
	t.Setenv(CacheEnv, "off")
	return dir
}

// runs returns the arguments of each run of the fake kiln.
func runs(t *testing.T, dir string) []string {
	data, _ := os.ReadFile(filepath.Join(dir, "runs"))
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestFallback(t *testing.T) {
	dir := fake(t)
	resp := serve(t, Options{}, request(t, nil), summary)
	if resp.Error != nil || len(resp.File) != 1 || resp.File[0].GetContent() != "fallback 2024 EDITION_2024 1 M" {
		t.Fatalf("error %q, files %v", resp.GetError(), resp.File)
	}
	if got := runs(t, dir); len(got) != 1 || got[0] != "--emit=plugin-context -" {
		t.Errorf("kiln ran with %q, want the set on stdin", got)
	}
	data, err := os.ReadFile(filepath.Join(dir, "input.binpb"))
	var set descriptorpb.FileDescriptorSet
	if err != nil || proto.Unmarshal(data, &set) != nil || len(set.File) != 1 || set.File[0].GetName() != "a.proto" {
		t.Errorf("kiln was given %v, %v", &set, err)
	}
	os.WriteFile(filepath.Join(dir, "fail"), nil, 0o644)
	if resp := serve(t, Options{}, request(t, nil), summary); !strings.Contains(resp.GetError(), "could not compile the request's files (exit status 1):\nerror[proto::link]: no such type") {
		t.Errorf("when kiln fails: %q", resp.GetError())
	}
}

// An older kiln, which takes "-" for a proto, is run on files.
func TestOldKiln(t *testing.T) {
	dir := fake(t)
	os.WriteFile(filepath.Join(dir, "old"), nil, 0o644)
	resp := serve(t, Options{}, request(t, nil), summary)
	if resp.Error != nil || len(resp.File) != 1 || resp.File[0].GetContent() != "fallback 2024 EDITION_2024 1 M" {
		t.Fatalf("error %q, files %v", resp.GetError(), resp.File)
	}
	if got := runs(t, dir); len(got) != 2 || !strings.HasPrefix(got[1], "--emit=plugin-context=") {
		t.Errorf("kiln ran with %q", got)
	}
}
