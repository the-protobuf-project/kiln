// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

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
// request's descriptors, once, or read from the cache of an earlier run (see
// CacheEnv). See KilnEnv.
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
	if err := CheckKiln(c.GetKilnVersion(), g.minKiln); err != nil {
		return nil, err
	}
	return c, nil
}

// runKiln has kiln make the Context of the files of req, or reads it from
// the cache when kiln made it before for the same files, kiln and kiln.yaml.
func runKiln(req *pluginpb.CodeGeneratorRequest) (*pluginv1.Context, error) {
	path, err := FindKiln()
	if err != nil {
		return nil, err
	}
	set, err := proto.MarshalOptions{Deterministic: true}.Marshal(descriptorSet(req))
	if err != nil {
		return nil, err
	}
	cache := openCache(path, set)
	if data := cache.get(); data != nil {
		c := &pluginv1.Context{}
		if proto.Unmarshal(data, c) == nil {
			return c, nil
		}
		cache.drop()
	}
	data, err := askKiln(path, set)
	if err != nil {
		return nil, err
	}
	c := &pluginv1.Context{}
	if err := proto.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("%s wrote a Context that does not decode: %w", path, err)
	}
	cache.put(data)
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
