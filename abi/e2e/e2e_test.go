// Package e2e uses tpp_kiln.abi from another Bazel module, as a plugin
// built with Bazel would.
package e2e

import (
	"bytes"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/header"
	"github.com/the-protobuf-project/kiln/abi/go/naming"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// The Go code of the contract names its messages.
func TestContract(t *testing.T) {
	if got := (&pluginv1.Context{}).ProtoReflect().Descriptor().FullName(); got != "kiln.plugin.v1.Context" {
		t.Errorf("Context is %s", got)
	}
}

// A plugin answers an empty request with the file it writes.
func TestServe(t *testing.T) {
	var out bytes.Buffer
	err := plugin.Options{}.Serve(bytes.NewReader(nil), &out, func(g *plugin.Gen) error {
		g.Write("hello.txt", []byte(header.Render("#", header.Info{})+"\nhello\n"))
		return nil
	})
	if err != nil || !strings.Contains(out.String(), "hello.txt") {
		t.Errorf("Serve: %v, response %q", err, out.String())
	}
}

// The naming helpers work.
func TestNaming(t *testing.T) {
	if got := naming.GoName("book_shelf"); got != "BookShelf" {
		t.Errorf("GoName = %q", got)
	}
}
