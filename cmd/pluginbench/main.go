// Command pluginbench times a kiln plugin under kiln, protoc and buf, on two
// small API packages that import googleapis: 29 files, a descriptor set of
// about 240 KB. It prints the median of each case as a Markdown table, the
// size of the plugin Context, and a digest of each case's output, so that two
// builds can be compared for speed and for the bytes they write.
//
//	kiln plugin new bench /tmp/protoc-gen-bench
//	(cd /tmp/protoc-gen-bench && go build)
//	go run ./cmd/pluginbench -kiln $(which kiln) -plugin /tmp/protoc-gen-bench/protoc-gen-bench
//
// It needs protoc and buf on PATH; buf reads googleapis from the BSR, or from
// its cache, at the commit of testdata/buf.lock.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	kiln := flag.String("kiln", "kiln", "the kiln to time")
	plugin := flag.String("plugin", "", "the protoc-gen-NAME to time, as \"kiln plugin new NAME\" writes it")
	runs := flag.Int("runs", 11, "runs of each case")
	data := flag.String("testdata", "cmd/pluginbench/testdata", "the directory with buf.yaml and proto/")
	flag.Parse()
	if *plugin == "" {
		fmt.Fprintln(os.Stderr, "pluginbench: -plugin is required")
		os.Exit(2)
	}
	if err := bench(*kiln, *plugin, *data, *runs); err != nil {
		fmt.Fprintln(os.Stderr, "pluginbench:", err)
		os.Exit(1)
	}
}

// bench builds the descriptor set and times every case.
func bench(kiln, plugin, data string, runs int) error {
	var err error
	if kiln, err = absProgram(kiln); err != nil {
		return err
	}
	if plugin, err = filepath.Abs(plugin); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "pluginbench-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	set := filepath.Join(work, "set.binpb")
	if _, err := run(data, nil, nil, "buf", "build", "-o", set); err != nil {
		return err
	}
	e := &env{kiln: kiln, plugin: plugin, set: set, work: work}
	if err := e.describe(); err != nil {
		return err
	}
	fmt.Printf("\n| case | median | min | output |\n| --- | ---: | ---: | --- |\n")
	for _, c := range e.cases() {
		times, digest, err := e.time(c, runs)
		if err != nil && c.optional {
			fmt.Printf("| %s | not supported | | |\n", c.name)
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
		fmt.Printf("| %s | %s | %s | %s |\n", c.name, ms(median(times)), ms(times[0]), digest)
	}
	return nil
}

// ms prints d in milliseconds.
func ms(d time.Duration) string {
	return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
}
