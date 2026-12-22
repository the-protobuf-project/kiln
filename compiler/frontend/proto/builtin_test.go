package proto

import (
	"runtime/debug"
	"testing"
)

// protovalidateModule and protovalidateVersion name the built-in
// buf/validate/validate.proto. A bump of the module in go.mod fails
// TestProtovalidateVersion until the version here and in the README follow.
const (
	protovalidateModule  = "buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go"
	protovalidateVersion = "v1.36.12-20260709200747-435963d16310.1"
)

func TestProtovalidateBuiltIn(t *testing.T) {
	res, diags, err := run(t, Options{
		Inputs:      []string{"builtin/use/acme"},
		ImportPaths: []string{"builtin/use"},
	})
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	want(t, diags)
	if len(res.Files) != 1 {
		t.Fatalf("files = %v", res.Files)
	}
	imp := res.Files[0].Imports().Get(0)
	if imp.Path() != "buf/validate/validate.proto" || imp.Messages().ByName("FieldRules") == nil {
		t.Errorf("import = %s", imp.Path())
	}
}

func TestProtovalidateImportPathWins(t *testing.T) {
	res, diags, err := run(t, Options{
		Inputs:      []string{"builtin/copy/acme"},
		ImportPaths: []string{"builtin/copy"},
	})
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	want(t, diags)
	imp := res.Files[0].Imports().Get(0)
	if imp.Messages().ByName("FromCopy") == nil || imp.Messages().ByName("FieldRules") != nil {
		t.Errorf("the built-in file was used instead of the copy on the import path")
	}
}

func TestProtovalidateNothingWider(t *testing.T) {
	for _, path := range []string{"buf/other.proto", "buf/validate.proto", "bufx/validate/validate.proto"} {
		if _, err := findBuiltin(path, false); err == nil {
			t.Errorf("%s resolves", path)
		}
	}
}

func TestProtovalidateVersion(t *testing.T) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Skip("no build info")
	}
	for _, dep := range info.Deps {
		if dep.Path == protovalidateModule {
			if dep.Version != protovalidateVersion {
				t.Errorf("built-in protovalidate is %s, the test and docs name %s", dep.Version, protovalidateVersion)
			}
			return
		}
	}
	t.Errorf("%s is not linked in", protovalidateModule)
}
