// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// Compiler returns the program that runs the plugin and its version, for
// the header of a generated file (see header.Info): "kiln v0.4.0" when kiln
// runs it, and "protoc v6.31.1" when protoc or buf does and the request says
// which version. It is "" when the request does not say, which header writes
// as "protoc (unknown)", as protoc-gen-go does. The tests of "kiln plugin
// test" and plugintest send no version, so golden files do not change with
// kiln's version and are the same under kiln and protoc. Compiler never runs
// kiln.
func (g *Gen) Compiler() string {
	if v := g.sent().GetKilnVersion(); v != "" {
		return "kiln v" + strings.TrimPrefix(v, "v")
	}
	v := g.Request.GetCompilerVersion()
	if v == nil {
		return ""
	}
	s := fmt.Sprintf("protoc v%d.%d.%d", v.GetMajor(), v.GetMinor(), v.GetPatch())
	if v.GetSuffix() != "" {
		s += "-" + v.GetSuffix()
	}
	return s
}

// sent returns the Context that came with the request, or nil. It is decoded
// once.
func (g *Gen) sent() *pluginv1.Context {
	if !g.sentRead {
		g.sentRead = true
		var a pluginv1.Attachment
		if proto.Unmarshal(g.raw, &a) == nil {
			g.sentContext = a.KilnContext
		}
	}
	return g.sentContext
}
