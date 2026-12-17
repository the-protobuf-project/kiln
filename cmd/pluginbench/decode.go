package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// decodeRuns is how often the Context is decoded in process.
const decodeRuns = 51

// decodeTimes prints how long a plugin takes to decode the graph and the
// facts of the request that kiln would send, with the Context in raw
// attached: with encoding/json, as abi/go did before it used
// encoding/json/v2; with Gen.IR and Gen.Facts; and with Gen.IRFile and
// Gen.FactsFile for each file to generate. Each is the median of decodeRuns
// runs, each on a new Gen.
func decodeTimes(set string, raw []byte) error {
	req, err := request(set, raw)
	if err != nil {
		return err
	}
	var v1, all, files []time.Duration
	for range decodeRuns {
		err := plugin.Options{}.Serve(bytes.NewReader(req), io.Discard, func(g *plugin.Gen) error {
			c, err := g.Context()
			if err != nil {
				return err
			}
			if err := timed(&v1, func() error { return decodeV1(c) }); err != nil {
				return err
			}
			if err := timed(&all, func() error { return decodeAll(g) }); err != nil {
				return err
			}
			return timed(&files, func() error { return decodeFiles(g) })
		})
		if err != nil {
			return err
		}
	}
	fmt.Printf("decoding the graph and the facts in the plugin (median of %d):\n", decodeRuns)
	fmt.Printf("  encoding/json, every file          %s\n", ms(sorted(v1)))
	fmt.Printf("  Gen.IR and Gen.Facts, every file   %s\n", ms(sorted(all)))
	fmt.Printf("  Gen.IRFile and Gen.FactsFile, the files to generate   %s\n", ms(sorted(files)))
	return nil
}

// timed runs f and adds how long it took to times.
func timed(times *[]time.Duration, f func() error) error {
	start := time.Now()
	err := f()
	*times = append(*times, time.Since(start))
	return err
}

// sorted returns the median of times.
func sorted(times []time.Duration) time.Duration {
	slices.Sort(times)
	return median(times)
}

// decodeV1 decodes the graph and the facts of c with encoding/json.
func decodeV1(c *pluginv1.Context) error {
	var ir irv1.Document
	if err := json.Unmarshal(c.GetIr(), &ir); err != nil {
		return err
	}
	var facts factsv1.Document
	return json.Unmarshal(c.GetFacts(), &facts)
}

// decodeAll decodes the graph and the facts of every file.
func decodeAll(g *plugin.Gen) error {
	if _, err := g.IR(); err != nil {
		return err
	}
	_, err := g.Facts()
	return err
}

// decodeFiles decodes the graph and the facts of each file to generate.
func decodeFiles(g *plugin.Gen) error {
	for _, fd := range g.Generate {
		if _, err := g.IRFile(fd.Path()); err != nil {
			return err
		}
		if _, err := g.FactsFile(fd.Path()); err != nil {
			return err
		}
	}
	return nil
}

// request returns the encoded request of the files in the descriptor set at
// set, with the Context raw attached as kiln attaches it.
func request(set string, raw []byte) ([]byte, error) {
	data, err := os.ReadFile(set)
	if err != nil {
		return nil, err
	}
	files := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(data, files); err != nil {
		return nil, err
	}
	req, err := proto.Marshal(&pluginpb.CodeGeneratorRequest{FileToGenerate: generate, ProtoFile: files.GetFile()})
	if err != nil {
		return nil, err
	}
	c := &pluginv1.Context{}
	if err := proto.Unmarshal(raw, c); err != nil {
		return nil, err
	}
	more, err := proto.Marshal(&pluginv1.Attachment{KilnContext: c})
	return append(req, more...), err
}
