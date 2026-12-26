// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// TestKilnVersions checks the cases of abi/testdata/kilnversion.json, which
// the Rust and C tests read too.
func TestKilnVersions(t *testing.T) {
	data, err := os.ReadFile("../../testdata/kilnversion.json")
	var shared struct {
		Cases []struct{ Kiln, Minimum, Result string }
	}
	if err == nil {
		err = json.Unmarshal(data, &shared)
	}
	if err != nil || len(shared.Cases) == 0 {
		t.Fatalf("kilnversion.json: %v", err)
	}
	for _, c := range shared.Cases {
		got := "ok"
		if err := CheckKiln(c.Kiln, c.Minimum); err != nil {
			got = "old"
			if strings.Contains(err.Error(), "minimum kiln is") {
				got = "bad_minimum"
			}
		}
		if got != c.Result {
			t.Errorf("kiln %q, minimum %q: %s, want %s", c.Kiln, c.Minimum, got, c.Result)
		}
	}
}

// TestMinimumKiln checks that a Context from a kiln older than MinimumKiln
// fails every read, with both versions in the error, and that a newer one
// or one with no version does not.
func TestMinimumKiln(t *testing.T) {
	for version, fails := range map[string]bool{"0.3.0": true, "0.5.0": false, "": false} {
		req := request(t, &pluginv1.Context{KilnVersion: version, IrFormat: irv1.Version, FactsFormat: factsv1.Version})
		var got error
		resp := serve(t, Options{MinimumKiln: "0.5.0"}, req, func(g *Gen) error {
			_, got = g.Context()
			return nil
		})
		if resp.GetError() != "" || (got != nil) != fails {
			t.Errorf("kiln %q: %v %q", version, got, resp.GetError())
		}
		if fails && (!strings.Contains(got.Error(), "kiln 0.5.0 or newer") || !strings.Contains(got.Error(), "kiln 0.3.0 made")) {
			t.Errorf("kiln %q: %v", version, got)
		}
	}
}
