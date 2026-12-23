// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import "fmt"

// The refusals have the texts of protoc-gen-go v1.36, so that a plugin which
// moves from protogen to this package fails with the same words.

// docURL is the page that protoc-gen-go names in its refusals.
const docURL = "https://protobuf.dev/reference/go/go-generated#package"

// noImportPath says that neither go_package nor an M parameter names the Go
// package of file.
func noImportPath(file string) error {
	return fmt.Errorf(
		"unable to determine Go import path for %q\n\n"+
			"Please specify either:\n"+
			"\t• a \"go_package\" option in the .proto source file, or\n"+
			"\t• a \"M\" argument on the command line.\n\n"+
			"See %v for more information.\n",
		file, docURL)
}

// badImportPath says that importPath has neither a dot nor a slash, so it is
// most likely a package name.
func badImportPath(importPath, file string) error {
	return fmt.Errorf(
		"invalid Go import path %q for %q\n\n"+
			"The import path must contain at least one period ('.') or forward slash ('/') character.\n\n"+
			"See %v for more information.\n",
		importPath, file, docURL)
}

// checkAnnotate refuses a value of annotate_code that is not a boolean.
func checkAnnotate(key, value string) error {
	switch value {
	case "true", "", "false":
		return nil
	}
	return fmt.Errorf(`bad value for parameter %q: want "true" or "false"`, key)
}

// checkAPILevel refuses a value of default_api_level, or of
// apilevelM<file>, that is not an API level.
func checkAPILevel(key, value string) error {
	switch value {
	case "API_OPEN", "API_HYBRID", "API_OPAQUE":
		return nil
	}
	return fmt.Errorf(`unknown API level %q for parameter %q: want "API_OPEN", "API_HYBRID" or "API_OPAQUE"`, value, key)
}
