// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"errors"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// contextField is the field of the request that holds kiln's Context (see
// pluginv1.Attachment). CodeGeneratorRequest does not declare it, so it is
// among the unknown fields of a decoded request.
const contextField = 536870911

// StripContext returns req encoded as protoc sends it: without kiln's
// Context, and with every other field, known or not. A plugin that hands
// its request to another program, such as protoc-gen-go run as a child,
// sends this, so that the other program need not skip the Context. req is
// not changed.
func StripContext(req *pluginpb.CodeGeneratorRequest) ([]byte, error) {
	out := proto.Clone(req).(*pluginpb.CodeGeneratorRequest)
	var kept []byte
	for unknown := out.ProtoReflect().GetUnknown(); len(unknown) > 0; {
		num, _, n := protowire.ConsumeField(unknown)
		if n < 0 {
			return nil, errors.New("the unknown fields of the request do not decode")
		}
		if num != contextField {
			kept = append(kept, unknown[:n]...)
		}
		unknown = unknown[n:]
	}
	out.ProtoReflect().SetUnknown(kept)
	return proto.MarshalOptions{Deterministic: true}.Marshal(out)
}

// NewGen returns a Gen for a request that the plugin made or changed, such
// as its own with the files of a reference image added. The Context that
// kiln sent covers only the files kiln saw, so the Gen of Run has no graph
// and no facts for a file added later. This Gen has them for every file of
// req: it does not use a Context that req carries, and has kiln make one
// from the files of req when it is first asked, as a Gen does under protoc
// (see Gen.Context, KilnEnv and CacheEnv). An error of that run is the error
// of Context, IR, Facts, IRFile and FactsFile.
//
// Use it to read. What is written to it is not part of the plugin's
// response.
func NewGen(req *pluginpb.CodeGeneratorRequest) (*Gen, error) {
	return Options{}.NewGen(req)
}

// NewGen is the package's NewGen with the plugin's Options: its Context is
// checked against MinimumKiln, as that of Serve is.
func (o Options) NewGen(req *pluginpb.CodeGeneratorRequest) (*Gen, error) {
	data, err := StripContext(req)
	if err != nil {
		return nil, err
	}
	g, err := newGen(data)
	if err != nil {
		return nil, err
	}
	g.minKiln = o.MinimumKiln
	return g, nil
}
