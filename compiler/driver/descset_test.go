package driver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// TestDescriptorSet checks that a descriptor set gives the graph that its
// protos give, and that it lints.
func TestDescriptorSet(t *testing.T) {
	for _, dir := range []string{"../frontend/proto/testdata/modern", "../../cmd/kiln/testdata/library"} {
		var c diag.Collector
		protos, err := Load(context.Background(), Options{Inputs: []string{dir}, ImportPaths: []string{dir}}, &c)
		if err != nil {
			t.Fatalf("%s: %v: %v", dir, err, c.All())
		}
		data, err := protoc.DescriptorSet(protos.Descriptors)
		set := filepath.Join(t.TempDir(), "api.binpb")
		if err != nil || os.WriteFile(set, data, 0o644) != nil {
			t.Fatal(err)
		}
		if !HasDescriptors([]string{set}) || HasSource([]string{set}) {
			t.Error("a descriptor set has no descriptors, or has source")
		}
		res, err := Load(context.Background(), Options{Inputs: []string{set}}, &c)
		if err != nil {
			t.Fatalf("%s: %v: %v", dir, err, c.All())
		}
		if got, want := text.Print(res.Module), text.Print(protos.Module); got != want {
			t.Errorf("%s: the set gives\n%s\nand the protos\n%s", dir, got, want)
		}
		if len(res.Descriptors) == 0 || len(res.Roots) != len(res.Descriptors) {
			t.Errorf("%s: %d descriptors, %d roots", dir, len(res.Descriptors), len(res.Roots))
		}
		if err := Lint(res, nil, &c); err != nil {
			t.Errorf("%s: lint: %v", dir, err)
		}
	}
}
