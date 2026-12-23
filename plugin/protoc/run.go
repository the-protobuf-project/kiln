package protoc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// Generator is a protoc plugin to run.
type Generator struct {
	// Name is the plugin's name without the protoc-gen- prefix.
	Name string
	// Path is the program to run. See Find.
	Path string
	// Param is the parameter string passed to the plugin.
	Param string
	// Context, when set, is attached to the request. See NewContext.
	Context *pluginv1.Context
	// Env holds more KEY=VALUE pairs for the program's environment, after
	// kiln's own.
	Env []string
	// Dir is the directory the program runs in; "" is kiln's own.
	Dir string
}

// File is one generated file.
type File struct {
	// Name is the path the generator chose, relative to the output
	// directory and with forward slashes. It never leaves that directory.
	Name    string
	Content []byte
	// InsertionPoint, when set, says Content is not a file of its own: it
	// goes into the file Name, which was made before, at this point. See
	// Insert.
	InsertionPoint string
}

// Find looks for protoc-gen-NAME on PATH.
func Find(name string) (Generator, error) {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return Generator{}, fmt.Errorf("%q is not a generator name", name)
	}
	path, err := exec.LookPath("protoc-gen-" + name)
	if err != nil {
		return Generator{}, fmt.Errorf("no protoc-gen-%s on PATH", name)
	}
	return Generator{Name: name, Path: path}, nil
}

// Run runs g on roots and returns the files it made, in the order it made
// them. Nothing is written to disk. What the program prints to its stderr
// goes to stderr.
func (g Generator) Run(ctx context.Context, roots []protoreflect.FileDescriptor, stderr io.Writer) ([]File, error) {
	req, err := Request(roots, g.Param)
	if err != nil {
		return nil, err
	}
	in, err := Encode(req, g.Context)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, g.Path)
	cmd.Dir = g.Dir
	if len(g.Env) > 0 {
		cmd.Env = append(os.Environ(), g.Env...)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(in), &out, stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("protoc-gen-%s did not finish: %w", g.Name, err)
	}
	var resp pluginpb.CodeGeneratorResponse
	if err := proto.Unmarshal(out.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("protoc-gen-%s did not answer with a CodeGeneratorResponse: %w", g.Name, err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("protoc-gen-%s: %s", g.Name, resp.GetError())
	}
	if err := supported(req, &resp); err != nil {
		return nil, fmt.Errorf("protoc-gen-%s %w", g.Name, err)
	}
	files, err := collect(&resp)
	if err != nil {
		return nil, fmt.Errorf("protoc-gen-%s %w", g.Name, err)
	}
	return files, nil
}

// supported reports a feature the requested files use and the generator
// does not say it understands. Such a generator may produce wrong code
// without an error, so protoc refuses its output and so does kiln.
func supported(req *pluginpb.CodeGeneratorRequest, resp *pluginpb.CodeGeneratorResponse) error {
	has := func(f pluginpb.CodeGeneratorResponse_Feature) bool { return resp.GetSupportedFeatures()&uint64(f) != 0 }
	for _, f := range req.SourceFileDescriptors {
		if f.GetSyntax() == "editions" {
			if !has(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS) {
				return fmt.Errorf("does not support editions, which %s uses", f.GetName())
			}
			if e := int32(f.GetEdition()); e < resp.GetMinimumEdition() || e > resp.GetMaximumEdition() {
				return fmt.Errorf("supports %s, and %s is in %s", editions(resp), f.GetName(), f.GetEdition())
			}
		}
		if usesOptional(f.GetMessageType()) && !has(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL) {
			return fmt.Errorf("does not support proto3 optional fields, which %s uses", f.GetName())
		}
	}
	return nil
}

// editions says which editions resp declares, such as "the editions from
// EDITION_PROTO2 to EDITION_2023".
func editions(resp *pluginpb.CodeGeneratorResponse) string {
	lo, hi := descriptorpb.Edition(resp.GetMinimumEdition()), descriptorpb.Edition(resp.GetMaximumEdition())
	if hi == descriptorpb.Edition_EDITION_UNKNOWN {
		return "editions but does not say which"
	}
	return fmt.Sprintf("the editions from %s to %s", lo, hi)
}

// usesOptional reports whether any field in msgs is a proto3 optional.
func usesOptional(msgs []*descriptorpb.DescriptorProto) bool {
	for _, m := range msgs {
		for _, f := range m.GetField() {
			if f.GetProto3Optional() {
				return true
			}
		}
		if usesOptional(m.GetNestedType()) {
			return true
		}
	}
	return false
}

// collect reads the files out of a response. A file with no name continues
// the one before it. A file with an insertion point is kept as it is, for
// Merge or Insert, and a name can have many of them.
func collect(resp *pluginpb.CodeGeneratorResponse) ([]File, error) {
	var out []File
	seen := map[string]bool{}
	for _, f := range resp.GetFile() {
		name := f.GetName()
		switch {
		case name == "" && len(out) == 0:
			return nil, errors.New("returned a file with no name")
		case name == "":
			last := &out[len(out)-1]
			last.Content = append(last.Content, f.GetContent()...)
			continue
		case !filepath.IsLocal(filepath.FromSlash(name)):
			return nil, fmt.Errorf("wants to write %q, which is outside the output directory", name)
		case f.GetInsertionPoint() != "":
			out = append(out, File{Name: name, Content: []byte(f.GetContent()), InsertionPoint: f.GetInsertionPoint()})
			continue
		case seen[name]:
			return nil, fmt.Errorf("returned %s twice", name)
		}
		seen[name] = true
		out = append(out, File{Name: name, Content: []byte(f.GetContent())})
	}
	return out, nil
}
