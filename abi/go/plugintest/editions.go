// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugintest

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// supports returns why protoc, buf and kiln would refuse resp for req: a
// file to generate is in an edition that resp does not claim. It is "" when
// they would take it.
func supports(req []byte, resp *pluginpb.CodeGeneratorResponse) string {
	r := &pluginpb.CodeGeneratorRequest{}
	if proto.Unmarshal(req, r) != nil {
		return ""
	}
	generate := map[string]bool{}
	for _, name := range r.GetFileToGenerate() {
		generate[name] = true
	}
	editions := resp.GetSupportedFeatures()&uint64(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS) != 0
	for _, f := range r.GetProtoFile() {
		if !generate[f.GetName()] || f.GetSyntax() != "editions" {
			continue
		}
		e := int32(f.GetEdition())
		if !editions || e < resp.GetMinimumEdition() || e > resp.GetMaximumEdition() {
			return fmt.Sprintf("the plugin supports the editions from %s to %s, and %s is in %s, so protoc, buf and kiln refuse its output",
				descriptorpb.Edition(resp.GetMinimumEdition()), descriptorpb.Edition(resp.GetMaximumEdition()), f.GetName(), f.GetEdition())
		}
	}
	return ""
}
