package driver

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// TestStoreDescriptorSet checks that a descriptor set, which has no text for
// the key, is in the key by its descriptors.
func TestStoreDescriptorSet(t *testing.T) {
	tr := newTree(t)
	protos := tr.opts
	set := Options{Inputs: []string{filepath.Join(tr.dir, "api.binpb")}, Config: protos.Config}
	// remake writes the set of the protos as they are now.
	remake := func() {
		var c diag.Collector
		res, err := Load(context.Background(), protos, &c)
		if err != nil {
			t.Fatalf("%v: %v", err, c.All())
		}
		data, err := protoc.DescriptorSet(res.Descriptors)
		if err != nil || os.WriteFile(set.Inputs[0], data, 0o644) != nil {
			t.Fatal(err)
		}
	}
	remake()
	tr.opts = set
	cold, added := tr.lint()
	if !added {
		t.Fatal("a first run on a set is not kept")
	}
	if warm, added := tr.lint(); added || !reflect.DeepEqual(cold, warm) {
		t.Errorf("a second run adds %v and reports %d, not %d", added, len(warm), len(cold))
	}
	tr.write("src/in.proto", "syntax = \"proto3\";\npackage acme.lint.v1;\nimport \"other.proto\";\n"+java+body("")+"\nmessage More {}\n")
	remake()
	if _, added := tr.lint(); !added {
		t.Error("a changed set does not miss")
	}
}
