// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

var update = flag.Bool("update", false, "rewrite abi/testdata/plugin")

// shared is where the tests of abi/rust read what this Go code encodes: a
// request, the Attachment kiln sends after it, and the response that the
// plugin summary gives for the two. The Rust plugin helpers must read the
// same and answer with the same bytes. The Context says where each file is.
const shared = "../../testdata/plugin"

func TestShared(t *testing.T) {
	t.Setenv(KilnEnv, "no-kiln-is-run")
	req := request(t, nil)
	attachment, err := proto.MarshalOptions{Deterministic: true}.Marshal(&pluginv1.Attachment{KilnContext: indexed(t, canned("attached"))})
	if err != nil {
		t.Fatal(err)
	}
	var resp bytes.Buffer
	if err := (Options{}).Serve(bytes.NewReader(append(req, attachment...)), &resp, summary); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"request.binpb": req, "attachment.binpb": attachment, "response.binpb": resp.Bytes()} {
		path := filepath.Join(shared, name)
		if *update {
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(data, want) {
			t.Errorf("%s is not what this code writes (run go test ./plugin -run TestShared -update): %v", path, err)
		}
	}
}
