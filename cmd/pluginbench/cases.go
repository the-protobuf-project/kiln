package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// generate lists the files to generate, the two API packages.
var generate = []string{
	"acme/library/v1/author.proto",
	"acme/library/v1/book.proto",
	"acme/library/v1/library_service.proto",
	"acme/shelf/v1/shelf.proto",
	"acme/shelf/v1/shelf_service.proto",
}

// env is what every case runs with.
type env struct {
	kiln, plugin, set, work string
}

// benchCase is one command to time. out is the directory it writes into, or
// "" when it writes a file of its own; prepare runs before each run.
type benchCase struct {
	name    string
	dir     string
	env     []string
	args    []string
	stdin   string
	out     string
	prepare func() error
	// optional is set for a case that an older kiln cannot run.
	optional bool
}

// cases returns the cases: the child kiln that a plugin runs under protoc and
// buf, then the plugin under kiln, protoc and buf.
func (e *env) cases() []benchCase {
	name := strings.TrimPrefix(filepath.Base(e.plugin), "protoc-gen-")
	out := filepath.Join(e.work, "out")
	noCache := []string{"KILN=" + e.kiln, "KILN_PLUGIN_CACHE=off"}
	cache := filepath.Join(e.work, "cache")
	warm := []string{"KILN=" + e.kiln, "KILN_PLUGIN_CACHE=" + cache}
	path := "PATH=" + filepath.Dir(e.plugin) + string(os.PathListSeparator) + os.Getenv("PATH")
	protoc := append([]string{"protoc", "--descriptor_set_in=" + e.set, "--plugin=protoc-gen-" + name + "=" + e.plugin, "--" + name + "_out=" + out}, generate...)
	template := fmt.Sprintf("{\"version\":\"v2\",\"plugins\":[{\"local\":%q,\"out\":%q,\"strategy\":\"directory\"}]}", e.plugin, out)
	buf := []string{"buf", "generate", e.set, "--template", template, "--path", "acme"}
	clean := func() error {
		if err := os.RemoveAll(out); err != nil {
			return err
		}
		return os.MkdirAll(out, 0o755)
	}
	return []benchCase{
		{name: "child: kiln --emit=plugin-context=FILE SET", args: []string{e.kiln, "--emit=plugin-context=" + filepath.Join(e.work, "context.binpb"), e.set}},
		{name: "child: kiln --emit=plugin-context - < SET", args: []string{e.kiln, "--emit=plugin-context", "-"}, stdin: e.set, optional: true},
		{name: "kiln --emit=" + name + "=DIR SET", env: []string{path}, args: []string{e.kiln, "--emit=" + name + "=" + out, e.set}, out: out, prepare: clean},
		{name: "protoc, no plugin (the floor)", args: append([]string{"protoc", "--descriptor_set_in=" + e.set, "--descriptor_set_out=" + filepath.Join(e.work, "out.binpb")}, generate...)},
		{name: "protoc", env: noCache, args: protoc, out: out, prepare: clean},
		{name: "protoc, cache warm", env: warm, args: protoc, out: out, prepare: clean},
		{name: "buf (strategy: directory)", env: noCache, args: buf, out: out, prepare: clean},
		{name: "buf (strategy: directory), cache warm", env: warm, args: buf, out: out, prepare: clean},
	}
}

// time runs c once to warm up, then runs times. It returns the durations,
// sorted, and the digest of what the last run wrote.
func (e *env) time(c benchCase, runs int) ([]time.Duration, string, error) {
	var times []time.Duration
	for i := range runs + 1 {
		if c.prepare != nil {
			if err := c.prepare(); err != nil {
				return nil, "", err
			}
		}
		took, err := runTimed(c, e.work)
		if err != nil {
			return nil, "", err
		}
		if i > 0 {
			times = append(times, took)
		}
	}
	sortDurations(times)
	if c.out == "" {
		return times, "-", nil
	}
	digest, err := digestTree(c.out)
	return times, digest, err
}

// describe prints the size of the descriptor set and of the Context.
func (e *env) describe() error {
	set, err := os.ReadFile(e.set)
	if err != nil {
		return err
	}
	data, err := run(e.work, nil, nil, e.kiln, "--emit=plugin-context="+filepath.Join(e.work, "context.binpb"), e.set)
	if err != nil {
		return fmt.Errorf("%w: %s", err, data)
	}
	raw, err := os.ReadFile(filepath.Join(e.work, "context.binpb"))
	if err != nil {
		return err
	}
	c := &pluginv1.Context{}
	if err := proto.Unmarshal(raw, c); err != nil {
		return err
	}
	fmt.Printf("descriptor set: %d bytes, %d files to generate\n", len(set), len(generate))
	fmt.Printf("Context: %d bytes (ir %d, facts %d, %d files)\n", len(raw), len(c.GetIr()), len(c.GetFacts()), len(c.GetFiles()))
	return decodeTimes(e.set, raw)
}
