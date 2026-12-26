// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// Gen is one run of a plugin: what it was asked, and what it wrote.
type Gen struct {
	// Request is the request as it came.
	Request *pluginpb.CodeGeneratorRequest
	// Files holds the descriptors of every file of the request.
	Files *protoregistry.Files
	// Generate holds the files to generate code for, in the request's order.
	Generate []protoreflect.FileDescriptor

	raw      []byte
	minKiln  string
	keepDups bool
	kiln     *pluginv1.Context
	loaded   bool
	loadErr  error
	// sentContext is the Context that came with the request, once sentRead.
	sentContext *pluginv1.Context
	sentRead    bool
	ir          *irv1.Document
	facts       *factsv1.Document
	// files holds the Context's files by path, once indexed is called.
	files     map[string]*pluginv1.File
	irFiles   map[string]*irv1.File
	factFiles map[string]*factsv1.Document
	out       []*pluginpb.CodeGeneratorResponse_File
	written   map[string]bool
	err       error
}

// newGen reads an encoded request.
func newGen(data []byte) (*Gen, error) {
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(data, req); err != nil {
		return nil, fmt.Errorf("stdin holds no CodeGeneratorRequest: %w", err)
	}
	files, err := protodesc.NewFiles(&descriptorpb.FileDescriptorSet{File: req.GetProtoFile()})
	if err != nil {
		return nil, fmt.Errorf("the request's files do not link: %w", err)
	}
	g := &Gen{Request: req, Files: files, raw: data, written: map[string]bool{}, irFiles: map[string]*irv1.File{}, factFiles: map[string]*factsv1.Document{}}
	for _, name := range req.GetFileToGenerate() {
		fd, err := files.FindFileByPath(name)
		if err != nil {
			return nil, fmt.Errorf("the request asks for %s, which it does not hold", name)
		}
		g.Generate = append(g.Generate, fd)
	}
	return g, nil
}

// Param returns the parameter string, such as "paths=source_relative,lang=go".
func (g *Gen) Param() string { return g.Request.GetParameter() }

// Params returns the parameters as KEY=VALUE pairs, split at commas. A
// parameter with no "=" has the value "". A key given twice keeps its last
// value.
func (g *Gen) Params() map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(g.Param(), ",") {
		if p = strings.TrimSpace(p); p != "" {
			k, v, _ := strings.Cut(p, "=")
			out[k] = v
		}
	}
	return out
}

// Edition returns the edition of the file at path in the request: proto2 and
// proto3 are EDITION_PROTO2 and EDITION_PROTO3. It is EDITION_UNKNOWN for a
// file the request does not hold.
func (g *Gen) Edition(path string) descriptorpb.Edition {
	for _, f := range g.Request.GetProtoFile() {
		if f.GetName() != path {
			continue
		}
		switch f.GetSyntax() {
		case "", "proto2":
			return descriptorpb.Edition_EDITION_PROTO2
		case "proto3":
			return descriptorpb.Edition_EDITION_PROTO3
		}
		return f.GetEdition()
	}
	return descriptorpb.Edition_EDITION_UNKNOWN
}

// Write adds a file to the response. name is relative to the output
// directory and uses forward slashes. Writing one name twice is an error,
// which the response reports, unless Options.KeepDuplicates says to leave
// it to the host.
func (g *Gen) Write(name string, content []byte) {
	if g.written[name] && g.err == nil && !g.keepDups {
		g.err = fmt.Errorf("the plugin wrote %s twice", name)
	}
	g.written[name] = true
	g.out = append(g.out, &pluginpb.CodeGeneratorResponse_File{Name: proto.String(name), Content: proto.String(string(content))})
}
