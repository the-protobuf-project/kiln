// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// KilnEnv is the environment variable that says which kiln program to run
// when the request came from protoc or buf. When it is empty, kiln is looked
// for on PATH.
const KilnEnv = "KILN"

// ErrNoKiln is returned, wrapped, when the plugin needs kiln and cannot find
// it.
var ErrNoKiln = errors.New(`this plugin reads the API graph and facts from kiln, which is not installed: install it ("brew install --cask the-protobuf-project/tap/kiln", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path`)

// Context returns what kiln knows about the request's files. kiln sends it
// with the request; under protoc or buf it is made by running kiln on the
// request's descriptors, once. See KilnEnv.
func (g *Gen) Context() (*pluginv1.Context, error) {
	if !g.loaded {
		g.loaded = true
		g.kiln, g.loadErr = g.load()
	}
	return g.kiln, g.loadErr
}

// Attached reports whether the request came with kiln's Context, that is,
// whether kiln runs the plugin.
func (g *Gen) Attached() bool {
	return g.sent() != nil
}

// IR returns kiln's API graph of every file of the request.
func (g *Gen) IR() (*irv1.Document, error) {
	if g.ir == nil {
		c, err := g.Context()
		if err != nil {
			return nil, err
		}
		var doc irv1.Document
		if err := json.Unmarshal(c.GetIr(), &doc); err != nil {
			return nil, fmt.Errorf("kiln sent an API graph that does not decode: %w", err)
		}
		g.ir = &doc
	}
	return g.ir, nil
}

// Facts returns kiln's facts about every file of the request.
func (g *Gen) Facts() (*factsv1.Document, error) {
	if g.facts == nil {
		c, err := g.Context()
		if err != nil {
			return nil, err
		}
		var doc factsv1.Document
		if err := json.Unmarshal(c.GetFacts(), &doc); err != nil {
			return nil, fmt.Errorf("kiln sent facts that do not decode: %w", err)
		}
		g.facts = &doc
	}
	return g.facts, nil
}

// FindKiln returns the kiln program to run: the one KILN names, or else the
// one on PATH. It returns ErrNoKiln when there is none, and an error when
// KILN names no program.
func FindKiln() (string, error) {
	if path := os.Getenv(KilnEnv); path != "" {
		if _, err := exec.LookPath(path); err != nil {
			return "", fmt.Errorf("%s is %s, which is no program to run: %w", KilnEnv, path, err)
		}
		return path, nil
	}
	path, err := exec.LookPath("kiln")
	if err != nil {
		return "", ErrNoKiln
	}
	return path, nil
}

// load returns the attached Context, or runs kiln for one.
func (g *Gen) load() (*pluginv1.Context, error) {
	var a pluginv1.Attachment
	if err := proto.Unmarshal(g.raw, &a); err != nil {
		return nil, fmt.Errorf("the Context that kiln sent does not decode: %w", err)
	}
	c := a.GetKilnContext()
	if c == nil {
		var err error
		if c, err = runKiln(g.Request); err != nil {
			return nil, err
		}
	}
	if c.GetIrFormat() != irv1.Version || c.GetFactsFormat() != factsv1.Version {
		return nil, fmt.Errorf("kiln %s sent %s and %s, and this plugin reads %s and %s: use a plugin made for that kiln",
			c.GetKilnVersion(), c.GetIrFormat(), c.GetFactsFormat(), irv1.Version, factsv1.Version)
	}
	return c, nil
}

// runKiln writes the files of req as a descriptor set and has kiln make the
// Context of it.
func runKiln(req *pluginpb.CodeGeneratorRequest) (*pluginv1.Context, error) {
	path, err := FindKiln()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "kiln-plugin-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	set, err := proto.MarshalOptions{Deterministic: true}.Marshal(descriptorSet(req))
	if err != nil {
		return nil, err
	}
	in, out := filepath.Join(dir, "request.binpb"), filepath.Join(dir, "context.binpb")
	if err := os.WriteFile(in, set, 0o600); err != nil {
		return nil, err
	}
	var said bytes.Buffer
	cmd := exec.Command(path, "--emit=plugin-context="+out, in)
	cmd.Stdout, cmd.Stderr = &said, &said
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s could not compile the request's files (%v):\n%s", path, err, strings.TrimSpace(said.String()))
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("%s wrote no Context; it may be too old for this plugin: %w", path, err)
	}
	c := &pluginv1.Context{}
	if err := proto.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("%s wrote a Context that does not decode: %w", path, err)
	}
	return c, nil
}

// descriptorSet returns the files of req. A file to generate is taken from
// source_file_descriptors when the request has it, so options kept only in
// source are there, as they are when kiln compiles the protos itself.
func descriptorSet(req *pluginpb.CodeGeneratorRequest) *descriptorpb.FileDescriptorSet {
	source := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range req.GetSourceFileDescriptors() {
		source[f.GetName()] = f
	}
	set := &descriptorpb.FileDescriptorSet{}
	for _, f := range req.GetProtoFile() {
		if s := source[f.GetName()]; s != nil {
			f = s
		}
		set.File = append(set.File, f)
	}
	return set
}
