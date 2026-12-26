// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package plugin is the entry point of a kiln plugin written in Go.
//
// A kiln plugin is an ordinary protoc plugin: a program named protoc-gen-NAME
// that reads a CodeGeneratorRequest on stdin and writes a
// CodeGeneratorResponse on stdout. Its main is a few lines:
//
//	func main() {
//		plugin.Run(func(g *plugin.Gen) error {
//			graph, err := g.IR()
//			if err != nil {
//				return err
//			}
//			for _, f := range graph.Files { ... }
//			g.Write("out.txt", []byte("..."))
//			return nil
//		})
//	}
//
// Gen gives the request's descriptors, its parameters, and kiln's API graph
// and facts. When kiln runs the plugin they come with the request. When protoc
// or buf runs it, Gen runs the kiln program on the request's descriptors to
// get them, so the plugin gives the same output everywhere. A plugin that
// never asks for them does not need kiln at all.
//
// The response says the plugin supports editions, and which. Options sets the
// range; by default it is proto2 to edition 2024.
package plugin

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// The editions a plugin supports when its Options do not say.
const (
	DefaultMinimumEdition = descriptorpb.Edition_EDITION_PROTO2
	DefaultMaximumEdition = descriptorpb.Edition_EDITION_2024
)

// Options says how a plugin runs. The zero Options is fine for most.
type Options struct {
	// MinimumEdition and MaximumEdition are the editions the plugin
	// supports, both included. Zero means DefaultMinimumEdition and
	// DefaultMaximumEdition. protoc, buf and kiln refuse to run the plugin
	// on a file outside the range.
	MinimumEdition, MaximumEdition descriptorpb.Edition
	// NoEditions says the plugin does not support editions at all. The
	// response then leaves out FEATURE_SUPPORTS_EDITIONS and both editions,
	// as a plugin written before editions does, and protoc, buf and kiln
	// refuse to run it on a file of any edition, in their words for that.
	// proto2 and proto3 files are not affected.
	NoEditions bool
	// MinimumKiln is the oldest kiln the plugin works with, such as "0.5.0":
	// the first kiln that sends every member of the graph and facts it reads.
	// Members added to kiln.ir.v1 and kiln.facts.v1 keep the format, so an
	// older kiln sends the format the plugin reads without them. When it is
	// set, Gen.Context, and so everything that reads the graph or facts,
	// fails with an error that names both versions when an older kiln made
	// the Context. A Context with no version, as kiln plugin test makes,
	// passes, and so does one from a kiln built from a checkout, whose
	// version is no version. "" checks nothing.
	MinimumKiln string
	// KeepDuplicates hands back every file that the plugin writes under a
	// name it wrote before, and leaves the name to the host, as a plugin made
	// with protogen does: protoc fails the run, buf warns and keeps the first.
	// Without it, a name written twice fails the run in the plugin's words.
	KeepDuplicates bool
}

// Run reads the request from stdin, calls f, and writes the response to
// stdout, as Options{}.Run does.
func Run(f func(*Gen) error) {
	Options{}.Run(f)
}

// Run reads the request from stdin, calls f, and writes the response to
// stdout. An error that f returns goes into the response, where protoc, buf
// and kiln report it. When stdin or stdout fail, Run prints why and exits
// with status 1.
func (o Options) Run(f func(*Gen) error) {
	if err := o.Serve(os.Stdin, os.Stdout, f); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", filepath.Base(os.Args[0]), err)
		os.Exit(1)
	}
}

// Serve is Run with other streams, for tests. It returns an error only when
// in cannot be read, holds no request, or out cannot be written. An error
// that f returns, and one that Gen records, such as a file written twice,
// goes into the error of the response written to out, and Serve returns
// nil: a test must decode the response to see that the plugin failed.
func (o Options) Serve(in io.Reader, out io.Writer, f func(*Gen) error) error {
	data, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	g, err := newGen(data)
	if err != nil {
		return err
	}
	g.minKiln, g.keepDups = o.MinimumKiln, o.KeepDuplicates
	resp := &pluginpb.CodeGeneratorResponse{
		SupportedFeatures: proto.Uint64(uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)),
	}
	if !o.NoEditions {
		*resp.SupportedFeatures |= uint64(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS)
		resp.MinimumEdition = proto.Int32(int32(or(o.MinimumEdition, DefaultMinimumEdition)))
		resp.MaximumEdition = proto.Int32(int32(or(o.MaximumEdition, DefaultMaximumEdition)))
	}
	if err := f(g); err != nil {
		resp.Error = proto.String(err.Error())
	} else if err := g.err; err != nil {
		resp.Error = proto.String(err.Error())
	} else {
		resp.File = g.out
	}
	data, err = proto.Marshal(resp)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	return err
}

// or returns e, or def when e is zero.
func or(e, def descriptorpb.Edition) descriptorpb.Edition {
	if e == descriptorpb.Edition_EDITION_UNKNOWN {
		return def
	}
	return e
}
