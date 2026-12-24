// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package apilinter

import (
	"strings"
	"testing"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"github.com/googleapis/api-linter/v2/rules"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// shelf returns a file with one resource message that has the patterns.
func shelf(t *testing.T, patterns ...string) protoreflect.FileDescriptor {
	t.Helper()
	opts := &descriptorpb.MessageOptions{}
	proto.SetExtension(opts, annotations.E_Resource, &annotations.ResourceDescriptor{Type: "library.example.com/Shelf", Pattern: patterns})
	fd, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name: proto.String("shelf.proto"), Package: proto.String("example.v1"), Syntax: proto.String("proto3"),
		Dependency: []string{"google/api/resource.proto"},
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Shelf"), Options: opts, Field: []*descriptorpb.FieldDescriptorProto{{
			Name: proto.String("name"), Number: proto.Int32(1), JsonName: proto.String("name"),
			Type: descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
		}}}},
	}, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatal(err)
	}
	return fd
}

// TestEmptySegments checks that the rule about collection identifiers
// finishes on a pattern with an empty segment, and names the pattern.
func TestEmptySegments(t *testing.T) {
	registry := upstream.NewRuleRegistry()
	if err := rules.Add(registry); err != nil {
		t.Fatal(err)
	}
	name := upstream.RuleName(collections)
	rule, ok := registry[name]
	if !ok {
		t.Fatalf("no rule %s", collections)
	}
	for _, pattern := range []string{"shelves/{shelf}/", "shelves//{shelf}", "/shelves/{shelf}"} {
		a := ask(name, emptySegments(rule), shelf(t, "shelves/{shelf}", pattern))
		if len(a.errs) != 0 || len(a.problems) != 1 || !strings.Contains(a.problems[0].Message, `"`+pattern+`" has an empty segment`) {
			t.Errorf("%s: errors %v, problems %v", pattern, a.errs, a.problems)
		}
	}
	// Every other pattern is the linter's own to judge.
	if a := ask(name, emptySegments(rule), shelf(t, "Shelves/{shelf}")); len(a.errs) != 0 || len(a.problems) != 1 || strings.Contains(a.problems[0].Message, "empty segment") {
		t.Errorf("upper case: errors %v, problems %v", a.errs, a.problems)
	}
	if a := ask(name, emptySegments(rule), shelf(t, "shelves/{shelf}")); len(a.errs) != 0 || len(a.problems) != 0 {
		t.Errorf("a good pattern: errors %v, problems %v", a.errs, a.problems)
	}
}
