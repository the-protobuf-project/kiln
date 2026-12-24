// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package httprule

// The inputs of TestShared.

var parseInputs = []string{
	"/v1/books", "/v1/{name}", "/v1/{name=shelves/*/books/*}", "/v1/{name=**}", "/v1/{book.name=shelves/*}:archive",
	"/v1/*/x/**", "/v1/{parent=shelves/*}/books:batchGet", "/v1/a%20b/{x}", "/{a}/{b}", "/v1/{name=*}",
	"/v1/{a=x/**}", "/v1/a_b-c.d~e",
	// Errors.
	"", "v1/books", "/v1/", "/v1//x", "/v1/{", "/v1/{name", "/v1/{name=}", "/v1/{9a}", "/v1/{a.}", "/v1/**/x",
	"/v1/{a=**}/x", "/v1/{a}/{a}", "/v1/{a={b}}", "/v1:", "/v1/x:y:z", "/v1/a=b", "/v1/{a}}", "/v1/x*",
}

var decodeInputs = []string{"abc", "a%20b", "a%2Fb", "a%2fb", "%E2%9C%93", "%", "a%2", "%zz", "%FF", "%C3%A9t%C3%A9", "%41%42", "a%00b"}

// matchInputs are template, path and verb.
var matchInputs = [][3]string{
	{"/v1/books", "/v1/books", ""},
	{"/v1/books", "/v1/books/x", ""},
	{"/v1/{name}", "/v1/abc", ""},
	{"/v1/{name}", "/v1/", ""},
	{"/v1/{name}", "/v1/a%20b", ""},
	{"/v1/{name}", "/v1/a%2Fb", ""},
	{"/v1/{name}", "/v1/%zz", ""},
	{"/v1/{name}", "/v1/a%00b", ""},
	{"/v1/{name=shelves/*/books/*}", "/v1/shelves/s1/books/b%201", ""},
	{"/v1/{name=shelves/*/books/*}", "/v1/shelves/s1/notes/b1", ""},
	{"/v1/{name=**}", "/v1", ""},
	{"/v1/{name=**}", "/v1/a/b/c", ""},
	{"/v1/{name=**}", "/v1/a/%E2%9C%93", ""},
	{"/v1/{a=x/**}", "/v1/x", ""},
	{"/v1/{a=x/**}", "/v1/x/y/z", ""},
	{"/v1/{book.name=shelves/*}:archive", "/v1/shelves/s1", "archive"},
	{"/v1/{book.name=shelves/*}:archive", "/v1/shelves/s1", ""},
	{"/{a}/{b}", "/x/y", ""},
	{"/v1/*/x/**", "/v1/q/x", ""},
}

// pairInputs are compared and checked for overlap.
var pairInputs = [][2]string{
	{"/v1/books", "/v1/books"}, {"/v1/books", "/v1/*"}, {"/v1/*", "/v1/**"}, {"/v1", "/v1/**"},
	{"/v1", "/v1/books/**"}, {"/v1/books/**", "/v1/*"}, {"/v1/{name=books/*}", "/v1/books:batchGet"},
	{"/v1/{name=books/*}", "/v1/{other=books/*}"}, {"/v1/{a=**}", "/v1/{b=**}"}, {"/v1/x", "/v1/y"},
	{"/v1/a/*", "/v1/*/b"}, {"/v1/*:run", "/v1/*:stop"}, {"/v1/*:run", "/v1/*"}, {"/v1/*", "/v1/*:run"}, {"/v1/x/y", "/v1/**"}, {"/a/b/c", "/a/b"},
}

var tableInputs = [][]string{
	{"/v1/{name=shelves/*}", "/v1/shelves/default", "/v1/{name=**}", "/v1/shelves/*:archive", "/v1/{other=shelves/*}"},
	{"/v1", "/v1/books/**", "/v1/*", "/v1/**", "/v1/books/*", "/v1/books", "/v1/books:scan"},
	{"/a/*/c", "/a/b/*", "/a/b/c"},
}
