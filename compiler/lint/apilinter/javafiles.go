// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package apilinter

import (
	"fmt"
	"slices"
	"strings"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"github.com/googleapis/api-linter/v2/locations"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// consistency is the rule that wants the options of a package's files alike.
const consistency = "core::0191::file-option-consistency"

// javaFiles returns rule as it is, unless it is consistency. Then it returns
// the rule with java_multiple_files compared as each file has it in effect,
// not as written. Edition 2024 removed the option, so the rule reads false
// where it means true: a package that mixes editions could never pass, and
// one that disagrees would pass. Everything else is the rule's own, and the
// linter still decides where it runs.
func javaFiles(rule upstream.ProtoRule) upstream.ProtoRule {
	fr, ok := rule.(*upstream.FileRule)
	if !ok || string(fr.GetName()) != consistency {
		return rule
	}
	message := fmt.Sprintf("Option %q should be consistent throughout the package.", "java_multiple_files")
	w := *fr
	w.LintFile = func(f protoreflect.FileDescriptor) []upstream.Problem {
		problems := slices.DeleteFunc(fr.LintFile(f), func(q upstream.Problem) bool { return q.Message == message })
		imports := f.Imports()
		for i := range imports.Len() {
			dep := imports.Get(i).FileDescriptor
			if dep.Package() == f.Package() && javaMultipleFiles(dep) != javaMultipleFiles(f) {
				problems = append(problems, upstream.Problem{Message: message, Descriptor: f, Location: locations.FilePackage(f)})
			}
		}
		slices.SortStableFunc(problems, func(a, b upstream.Problem) int { return strings.Compare(a.Message, b.Message) })
		return problems
	}
	return &w
}

// javaMultipleFiles returns the java_multiple_files that f has in effect.
// From edition 2024 the option is gone, and each type gets its own file
// unless the type sets features.(pb.java).nest_in_file_class, which a file
// cannot set for all its types: so the file as a whole means true.
func javaMultipleFiles(f protoreflect.FileDescriptor) bool {
	if e, ok := f.(interface{ Edition() int32 }); ok && f.Syntax() == protoreflect.Editions &&
		e.Edition() >= int32(descriptorpb.Edition_EDITION_2024) {
		return true
	}
	opts, _ := f.Options().(*descriptorpb.FileOptions)
	return opts.GetJavaMultipleFiles()
}
