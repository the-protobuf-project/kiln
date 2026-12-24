// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//go:build goexperiment.jsonv2

package plugin

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// decodeOptions make encoding/json/v2 read JSON as encoding/json does: names
// match without regard to case, and a name twice or bad UTF-8 is not an
// error. kiln writes neither, so only a hand-made Context could tell.
var decodeOptions = json.JoinOptions(
	json.MatchCaseInsensitiveNames(true),
	jsontext.AllowDuplicateNames(true),
	jsontext.AllowInvalidUTF8(true),
)

// unmarshal decodes the graph or the facts with encoding/json/v2, which is
// about twice as fast as encoding/json for them. It is what Go 1.27 and
// later build, unless GOEXPERIMENT=nojsonv2 is set.
func unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v, decodeOptions)
}
