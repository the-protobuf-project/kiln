// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package apilinter

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// javaFilesAgree reports whether f and every file of its package that it
// imports have the same java_multiple_files in effect, which is what
// core::0191::file-option-consistency asks of them.
func javaFilesAgree(f protoreflect.FileDescriptor) bool {
	imports := f.Imports()
	for i := range imports.Len() {
		dep := imports.Get(i).FileDescriptor
		if dep.Package() == f.Package() && javaMultipleFiles(dep) != javaMultipleFiles(f) {
			return false
		}
	}
	return true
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
