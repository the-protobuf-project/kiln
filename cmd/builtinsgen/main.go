// Command builtinsgen makes compiler/frontend/proto/data/builtins.binpb.gz:
// the comments of the built-in protos, which kiln links in as descriptors that
// have none. It compiles the .proto text of every built-in file with kiln's own
// front end and writes the descriptors, with their source code info, as a
// gzip-compressed FileDescriptorSet.
//
// It reads text from three directories, which the caller gets at the revisions
// below; kiln never fetches them. Run it from the module root:
//
//	go run ./cmd/builtinsgen -googleapis G -protovalidate V -protobuf P
//
//	G  a checkout of github.com/googleapis/googleapis (google/api, google/rpc,
//	   google/type and google/longrunning below it)
//	V  the export of buf.build/bufbuild/protovalidate (buf export), which has
//	   buf/validate/validate.proto
//	P  the src directory of a checkout of github.com/protocolbuffers/protobuf
//	   (google/protobuf below it)
//
// The revisions are those the Go modules in go.mod were generated from. A
// test of compiler/frontend/proto checks that each file written here is the
// file linked into kiln, so it fails after a bump of one of the modules until
// this runs again with the new revisions. Today:
//
//	googleapis    6567f8c52f3e (2026-12-14), the last commit before the pinned
//	              google.golang.org/genproto 20261214173527-5f09e1c32006 and
//	              cloud.google.com/go/longrunning v1.5.0
//	protovalidate buf.build/bufbuild/protovalidate:435963d1631043e694e56e6bcc3c79c3
//	              (2026-07-09), the pinned buf.build/gen/go/bufbuild/protovalidate
//	              v1.36.12-20260709200747-435963d16310.1
//	protobuf      the tag v37.1 for every file below google/protobuf except two:
//	              json_enumvalue_options.proto is from commit 6ef18f6071c3
//	              (it had no go_package yet, as in protobuf-go v1.37.0-rc.1) and
//	              go_features.proto is from protobuf-go v1.37.0-rc.1 itself
//	              (src/google/protobuf in its module)
//
// The files that protoc-gen-go linked into Go packages lack what is marked
// retention = RETENTION_SOURCE, such as the declarations of extension ranges, so
// the generator removes it too (see retention.go). Only the source code info
// of the data is used when kiln runs.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var in sources
	out := flag.String("o", "compiler/frontend/proto/data/builtins.binpb.gz", "the file to write")
	flag.StringVar(&in.googleapis, "googleapis", "", "checkout of googleapis/googleapis")
	flag.StringVar(&in.protovalidate, "protovalidate", "", "export of buf.build/bufbuild/protovalidate")
	flag.StringVar(&in.protobuf, "protobuf", "", "the src directory of protocolbuffers/protobuf")
	flag.Parse()
	if in.googleapis == "" || in.protovalidate == "" || in.protobuf == "" {
		fmt.Fprintln(os.Stderr, "builtinsgen: -googleapis, -protovalidate and -protobuf are required")
		os.Exit(2)
	}
	if err := generate(in, *out); err != nil {
		fmt.Fprintln(os.Stderr, "builtinsgen:", err)
		os.Exit(1)
	}
}
