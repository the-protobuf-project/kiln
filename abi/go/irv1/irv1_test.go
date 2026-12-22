// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package irv1

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestRoundTrip decodes what kiln writes, in abi/testdata/formats, and
// encodes it again: nothing may be lost. The tests of abi/rust do the same.
func TestRoundTrip(t *testing.T) {
	files, err := filepath.Glob("../../testdata/formats/*.ir.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no files: %v", err)
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc Document
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if doc.Version != Version {
			t.Errorf("%s: version %q", path, doc.Version)
		}
		again, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		var want, got any
		if json.Unmarshal(data, &want) != nil || json.Unmarshal(again, &got) != nil || !reflect.DeepEqual(want, got) {
			t.Errorf("%s changes when it is decoded and encoded again", path)
		}
	}
}

// TestSource decodes source.ir.json, which has every member that only an
// OpenAPI document or a GraphQL schema has, checks some of them, and writes it
// again: the bytes are the same as kiln's, which indents a raw value.
func TestSource(t *testing.T) {
	data, err := os.ReadFile("../../testdata/formats/source.ir.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	f := doc.Files[0]
	pet := f.Messages[0]
	mt, watch := f.Services[0].Methods[0], f.Services[0].Methods[1]
	var owner bytes.Buffer
	if err := json.Compact(&owner, pet.SourceExtensions[1].Value); err != nil {
		t.Fatal(err)
	}
	switch {
	case f.Info.Title != "Pets" || f.Info.License.Identifier != "Apache-2.0" || len(f.Servers) != 2 || len(f.SecuritySchemes) != 4:
		t.Errorf("file: %+v", f)
	case f.Scalars[0].Name != "pets.UUID" || f.Scalars[0].SpecifiedBy == "":
		t.Errorf("scalars: %+v", f.Scalars)
	case pet.SourceName != "pet" || pet.SourceKind != "object" || !f.Messages[1].Synthetic:
		t.Errorf("messages: %+v", f.Messages)
	case owner.String() != `{"team":"pets","on_call":[1,2]}` || pet.SourceExtensions[0].Name != "x-immutable":
		t.Errorf("extensions: %+v", pet.SourceExtensions)
	case pet.Oneofs[0].Discriminator.Property != "kind" || pet.Fields[1].Arguments[0].Format != "int32":
		t.Errorf("oneof or arguments: %+v", pet)
	case mt.SourcePath != "/pets/{id}" || len(mt.Security) != 2 || len(mt.Security[1].Schemes) != 0:
		t.Errorf("method: %+v", mt)
	case mt.Upgrade.Protocol != "websocket" || mt.Upgrade.Frame != "pets.Pet" || len(mt.Upgrade.Headers) != 2 || !mt.Upgrade.Headers[0].Required || mt.Upgrade.Headers[0].Schema == nil:
		t.Errorf("upgrade: %+v", mt.Upgrade)
	case watch.Upgrade.Frame != "" || len(watch.Upgrade.FrameSchema) == 0 || mt.Upgrade.Headers[1].Schema != nil:
		t.Errorf("upgrade frame schema: %+v", watch.Upgrade)
	}
	again, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if string(again)+"\n" != string(data) {
		t.Errorf("source.ir.json changes when it is decoded and encoded again:\n%s", again)
	}
}
