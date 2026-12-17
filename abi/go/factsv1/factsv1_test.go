// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package factsv1

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestRoundTrip decodes what kiln writes, in abi/testdata/formats, and
// encodes it again: nothing may be lost. The tests of abi/rust do the same.
func TestRoundTrip(t *testing.T) {
	files, err := filepath.Glob("../../testdata/formats/*.facts.json")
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
