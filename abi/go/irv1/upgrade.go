// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package irv1

import "encoding/json"

// Upgrade is the 101 response of an OpenAPI operation, which switches to
// another protocol, such as a WebSocket. The input, the output and the
// streaming of the method do not change.
type Upgrade struct {
	// Protocol is in lower case, and set only when the document states it.
	Protocol string `json:"protocol,omitempty"`
	// Description is the description of the response, as written.
	Description string `json:"description,omitempty"`
	// Headers are the headers of the response in document order, as written.
	Headers []ResponseHeader `json:"headers,omitempty"`
	// Frame is the full name of the message that the content schema is.
	Frame string `json:"frame,omitempty"`
	// FrameSchema is the content schema as written, when Frame is not set.
	FrameSchema json.RawMessage `json:"frame_schema,omitempty"`
}

// ResponseHeader is one header of a response, as written.
type ResponseHeader struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Required    bool            `json:"required,omitempty"`
	Deprecated  bool            `json:"deprecated,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
}
