// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package httprule parses and compiles the path templates of
// google.api.http, the annotation that drives HTTP/JSON transcoding
// (AIP-127), and says whether the routes of an API can be told apart. A
// plugin that builds a route table imports it, so that every plugin reads a
// template the same way. It is the package service/httprule of protokit
// v1.4.4, which protoc-gen-http and protoc-gen-codemode each carried a copy
// of.
//
// The grammar it accepts is the one in google/api/http.proto:
//
//	Template  = "/" Segments [ Verb ] ;
//	Segments  = Segment { "/" Segment } ;
//	Segment   = "*" | "**" | Literal | Variable ;
//	Variable  = "{" FieldPath [ "=" Segments ] "}" ;
//	FieldPath = Ident { "." Ident } ;
//	Verb      = ":" Literal ;
//
// A template is parsed once ([Parse]) and compiled once ([Compile]) at build
// time. Compilation flattens the nested Variable form into a linear sequence of
// match segments plus a set of capture spans, which is the form a runtime can
// execute without carrying a parser: match positionally, then slice out each
// capture. Every gateway runtime generated from this IR ships that executor and
// nothing more, so no two runtimes can disagree about what a template means.
//
// The package also answers the question a router must answer before it serves
// anything: can two of these templates match the same request? [Conflicts]
// decides it exhaustively over a route set, so an ambiguous API is a build
// failure rather than a registration-order coin flip at runtime.
package httprule
