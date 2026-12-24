// Command kiln is the compiler. It is one command, in the manner of rustc:
// give it protos and it checks them; flags say what else to produce.
//
//	kiln [paths...]                       check the protos and print diagnostics
//	kiln api.yaml                         the same for an OpenAPI document
//	kiln schema.graphql                   the same for a GraphQL schema
//	kiln --emit=ir [paths...]             also print the IR as text
//	kiln --emit=ir-json=api.json [paths]  write the IR as JSON to a file
//	kiln --emit=go=gen,go-grpc=gen        run protoc-gen-go and protoc-gen-go-grpc
//	kiln --explain=KEY@NODE [paths...]    say what a fact is and why
//	kiln --print=fact-keys                list the facts, compiling nothing
//	kiln lsp [-I dir] [--config file]     a language server for editors
//	kiln plugin new NAME [DIR]            start a Go plugin, protoc-gen-NAME
//	kiln plugin test [--update] [DIR]     build a plugin and check its output
//
// It exits with 0 on success, 1 when an error was reported, and 2 when it
// was called wrongly.
package main

import "os"

func main() {
	tellPlugins()
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// tellPlugins sets KILN to this program for the plugins it runs, unless the
// caller set it: a plugin that runs kiln itself then finds the kiln that
// runs it, also when kiln is not on PATH.
func tellPlugins() {
	if os.Getenv("KILN") != "" {
		return
	}
	if exe, err := os.Executable(); err == nil {
		os.Setenv("KILN", exe)
	}
}
