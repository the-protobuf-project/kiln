package driver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

func TestRemoteInput(t *testing.T) {
	for _, in := range []string{"https://example.com/openapi.yaml", "https://example.com/graphql", "http://x/a.proto", "s3+x://b/k"} {
		var c diag.Collector
		_, err := Load(context.Background(), Options{Inputs: []string{in}}, &c)
		all := c.All()
		if !errors.Is(err, ErrFailed) || len(all) != 1 || all[0].Code != CodeRemote || all[0].Severity != diag.Error ||
			!strings.Contains(all[0].Message, "does not fetch "+in) {
			t.Errorf("%s: %v, %v", in, err, all)
		}
	}
}

func TestRemoteAgainst(t *testing.T) {
	var c diag.Collector
	err := Against(context.Background(), Options{Inputs: []string{"a.proto"}}, nil, "https://example.com/old.yaml", &c)
	if all := c.All(); !errors.Is(err, ErrFailed) || len(all) != 1 || all[0].Code != CodeRemote {
		t.Errorf("%v, %v", err, all)
	}
}

func TestRemoteNeedsMissingFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "https:", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(dir, "https:", "x", "api.yaml")
	if err := os.WriteFile(doc, []byte(shop), 0o644); err != nil {
		t.Fatal(err)
	}
	if isRemote(doc) || isRemote("api.yaml") {
		t.Error("a path was taken for a URL")
	}
	t.Chdir(dir)
	if isRemote("https://x/api.yaml") {
		t.Error("a file that exists was taken for a URL")
	}
	var c diag.Collector
	if _, err := Load(context.Background(), Options{Inputs: []string{"https://x/api.yaml"}}, &c); err != nil {
		t.Errorf("%v, %v", err, c.All())
	}
}
