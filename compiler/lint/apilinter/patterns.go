// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package apilinter

import (
	"fmt"
	"strings"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"github.com/googleapis/api-linter/v2/locations"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// collections is the rule that reads the first letter of each segment of a
// resource pattern.
const collections = "core::0122::resource-collection-identifiers"

// emptySegments returns rule as it is, unless it is collections. That rule
// stops with a runtime error on a pattern with an empty segment, such as
// "shelves/{shelf}/" or "shelves//{shelf}", and then says nothing about the
// rest of the file. The rule returned reports such a pattern, by name, and
// asks the linter's rule about every other message.
func emptySegments(rule upstream.ProtoRule) upstream.ProtoRule {
	mr, ok := rule.(*upstream.MessageRule)
	if !ok || string(mr.GetName()) != collections {
		return rule
	}
	w := *mr
	w.LintMessage = func(m protoreflect.MessageDescriptor) []upstream.Problem {
		for _, p := range resourcePatterns(m) {
			if p != "" && strings.Contains("/"+p+"/", "//") {
				return []upstream.Problem{{
					Message:    fmt.Sprintf("Resource pattern %q has an empty segment: remove the slash at its end, or the second of two slashes.", p),
					Descriptor: m,
					Location:   locations.MessageResource(m),
				}}
			}
		}
		return mr.LintMessage(m)
	}
	return &w
}

// The numbers of the option google.api.resource of a message, and of the
// field pattern of a google.api.ResourceDescriptor.
const (
	resourceOption = 1053
	patternField   = 2
)

// resourcePatterns returns the patterns of the google.api.resource of m, read
// from the encoded options, so that it does not matter which Go type holds
// the extension.
func resourcePatterns(m protoreflect.MessageDescriptor) []string {
	data, err := proto.Marshal(m.Options())
	if err != nil {
		return nil
	}
	var out []string
	each := func(data []byte, want protowire.Number, do func(val []byte)) {
		for len(data) > 0 {
			num, typ, n := protowire.ConsumeTag(data)
			if n < 0 {
				return
			}
			data = data[n:]
			if typ != protowire.BytesType {
				if n = protowire.ConsumeFieldValue(num, typ, data); n < 0 {
					return
				}
				data = data[n:]
				continue
			}
			val, n := protowire.ConsumeBytes(data)
			if n < 0 {
				return
			}
			if data = data[n:]; num == want {
				do(val)
			}
		}
	}
	each(data, resourceOption, func(res []byte) {
		each(res, patternField, func(p []byte) { out = append(out, string(p)) })
	})
	return out
}
