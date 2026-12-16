// Command protoc-gen-echo is a kiln plugin for tests. It writes what it was
// given: each file to generate, its edition, its messages and methods, and
// some of their facts.
package main

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

func main() {
	plugin.Run(func(g *plugin.Gen) error {
		graph, err := g.IR()
		if err != nil {
			return err
		}
		facts, err := g.Facts()
		if err != nil {
			return err
		}
		index := facts.Index()
		fact := func(kind, name, file, key string) string {
			return string(index[factsv1.Name{Kind: kind, Name: name, File: file}].Facts[key].Value)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "greeting %s\n", g.Params()["greeting"])
		for _, fd := range g.Generate {
			f := graph.File(fd.Path())
			fmt.Fprintf(&b, "%s %s syntax=%s edition=%s\n", f.Name, g.Edition(f.Name), f.Syntax, f.Edition)
			for _, m := range f.Messages {
				fmt.Fprintf(&b, "  message %s %q stored=%s\n", m.Name, m.Comment, fact("message", m.Name, f.Name, "aip.stored"))
			}
			for _, s := range f.Services {
				for _, m := range s.Methods {
					fmt.Fprintf(&b, "  method %s class=%s read_only=%s\n", m.Name, fact("method", m.Name, f.Name, "aip.method_class"), fact("method", m.Name, f.Name, "aip.read_only"))
				}
			}
		}
		g.Write("echo.txt", []byte(b.String()))
		return nil
	})
}
