// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//go:build !goexperiment.jsonv2

package plugin

import "encoding/json"

// unmarshal decodes the graph or the facts with encoding/json, where the
// toolchain has no encoding/json/v2: a Go SDK before 1.27, as Bazel can
// pick whatever go.mod says, or GOEXPERIMENT=nojsonv2. It reads the same,
// more slowly.
func unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
