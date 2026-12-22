package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	front "github.com/the-protobuf-project/kiln/compiler/frontend/proto"
)

// sources are the directories that hold the text of the built-in files.
type sources struct {
	googleapis, protovalidate, protobuf string
}

// roots returns the directories in the order imports are looked up.
func (s sources) roots() []string { return []string{s.googleapis, s.protovalidate, s.protobuf} }

// find returns the file at disk that holds path, or "" when no root has it.
func (s sources) find(path string) string {
	for _, root := range s.roots() {
		disk := filepath.Join(root, filepath.FromSlash(path))
		if info, err := os.Stat(disk); err == nil && !info.IsDir() {
			return disk
		}
	}
	return ""
}

// generate compiles every built-in file from its text and writes the set to
// out.
func generate(in sources, out string) error {
	var files []string
	var missing []string
	for _, path := range front.BuiltinPaths() {
		if disk := in.find(path); disk != "" {
			files = append(files, disk)
		} else {
			missing = append(missing, path)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no source for %s", strings.Join(missing, ", "))
	}
	var found diag.Collector
	res, err := front.Compile(context.Background(), front.Options{Inputs: files, ImportPaths: in.roots()}, &found)
	for _, d := range found.All() {
		fmt.Fprintln(os.Stderr, d.Code, d.Message)
	}
	if err != nil {
		return err
	}
	data, err := encode(res.Files)
	if err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

// encode returns the gzip-compressed FileDescriptorSet of the files, sorted by
// path. The bytes depend on nothing but the files.
func encode(files []protoreflect.FileDescriptor) ([]byte, error) {
	set := &descriptorpb.FileDescriptorSet{}
	for _, f := range files {
		fdp := protodesc.ToFileDescriptorProto(f)
		stripSource(fdp)
		set.File = append(set.File, fdp)
	}
	raw, err := proto.MarshalOptions{Deterministic: true}.Marshal(set)
	if err != nil {
		return nil, err
	}
	if len(set.File) == 0 {
		return nil, errors.New("nothing compiled")
	}
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
