package protoc_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// behave is the environment variable that turns the test binary into a
// protoc plugin. Its value says how the plugin behaves.
const behave = "KILN_TEST_PLUGIN"

func TestMain(m *testing.M) {
	if how := os.Getenv(behave); how != "" {
		plugin(how)
		return
	}
	os.Exit(m.Run())
}

// plugin answers one request the way how says.
func plugin(how string) {
	in, _ := io.ReadAll(os.Stdin)
	var req pluginpb.CodeGeneratorRequest
	if err := proto.Unmarshal(in, &req); err != nil {
		panic(err)
	}
	file := func(name, content string) *pluginpb.CodeGeneratorResponse_File {
		f := &pluginpb.CodeGeneratorResponse_File{Content: proto.String(content)}
		if name != "" {
			f.Name = proto.String(name)
		}
		return f
	}
	resp := &pluginpb.CodeGeneratorResponse{
		SupportedFeatures: proto.Uint64(uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)),
	}
	switch how {
	case "good":
		resp.File = append(resp.File, file("out/a.txt", strings.Join(req.FileToGenerate, " ")), file("", " "+req.GetParameter()))
	case "old":
		resp.SupportedFeatures = nil
	case "error":
		resp.Error = proto.String("no go_package")
	case "crash":
		fmt.Fprintln(os.Stderr, "panic: oh no")
		os.Exit(3)
	case "garbage":
		fmt.Print("hello")
		return
	case "escape":
		resp.File = append(resp.File, file("../a.txt", ""))
	case "twice":
		resp.File = append(resp.File, file("a.txt", ""), file("a.txt", ""))
	case "unnamed":
		resp.File = append(resp.File, file("", "x"))
	case "editions":
		resp.SupportedFeatures = proto.Uint64(*resp.SupportedFeatures | uint64(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS))
		resp.MinimumEdition = proto.Int32(int32(descriptorpb.Edition_EDITION_PROTO2))
		resp.MaximumEdition = proto.Int32(int32(descriptorpb.Edition_EDITION_2023))
	case "attached":
		var a pluginv1.Attachment
		if err := proto.Unmarshal(in, &a); err != nil {
			panic(err)
		}
		c := a.GetKilnContext()
		resp.File = append(resp.File, file("ctx.txt", fmt.Sprintf("%s %s %d", c.GetKilnVersion(), c.GetIrFormat(), len(c.GetFiles()))))
	case "insert":
		first, second := file("a.txt", "x\n"), file("a.txt", "y")
		first.InsertionPoint, second.InsertionPoint = proto.String("imports"), proto.String("imports")
		resp.File = append(resp.File, file("a.txt", "// @@protoc_insertion_point(imports)"), first, second, file("", " z\n"))
	}
	out, _ := proto.Marshal(resp)
	os.Stdout.Write(out)
}

// generate runs the test binary as a plugin that behaves as how says.
func generate(t *testing.T, how, src string) ([]protoc.File, string, error) {
	t.Helper()
	t.Setenv(behave, how)
	t.Setenv("GORACE", "atexit_sleep_ms=0") // or each run waits a second under -race
	var stderr bytes.Buffer
	g := protoc.Generator{Name: "fake", Path: os.Args[0], Param: "k=v"}
	files, err := g.Run(context.Background(), compile(t, map[string]string{"a.proto": src}), &stderr)
	return files, stderr.String(), err
}

const optional = `syntax = "proto3"; message M { message N { optional string s = 1; } }`

func TestRun(t *testing.T) {
	files, _, err := generate(t, "good", optional)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "out/a.txt" || string(files[0].Content) != "a.proto k=v" {
		t.Fatalf("files: %q", files)
	}
}

func TestRunProblems(t *testing.T) {
	const edition = `edition = "2023"; message M {}`
	for _, c := range []struct{ how, src, want string }{
		{"old", optional, "does not support proto3 optional fields, which a.proto uses"},
		{"good", edition, "does not support editions, which a.proto uses"},
		{"editions", "edition = \"2024\"; message M {}", "supports the editions from EDITION_PROTO2 to EDITION_2023, and a.proto is in EDITION_2024"},
		{"error", optional, "protoc-gen-fake: no go_package"},
		{"crash", optional, "did not finish: exit status 3"},
		{"garbage", optional, "did not answer with a CodeGeneratorResponse"},
		{"escape", optional, `"../a.txt", which is outside the output directory`},
		{"twice", optional, "returned a.txt twice"},
		{"unnamed", optional, "returned a file with no name"},
	} {
		_, stderr, err := generate(t, c.how, c.src)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.how, err, c.want)
		}
		if c.how == "crash" && !strings.Contains(stderr, "oh no") {
			t.Errorf("the plugin's stderr is lost: %q", stderr)
		}
	}
}

func TestFind(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := protoc.Find("go"); err == nil || !strings.Contains(err.Error(), "no protoc-gen-go on PATH") {
		t.Errorf("error %v", err)
	}
	if _, err := protoc.Find("../go"); err == nil {
		t.Error("a path was taken for a generator name")
	}
}
