package ir

// Upgrade is the 101 response of an OpenAPI operation, which switches to
// another protocol, such as a WebSocket. It is what the document says and the
// graph has no other place for: the method's input, output and streaming do not
// change. It is written in the JSON only, as the other source-only members.
type Upgrade struct {
	// Protocol is in lower case. It is set only when the document states it:
	// by the Upgrade header of the response, else by a header of RFC 6455.
	Protocol string
	// Description is the description of the response, as written.
	Description string
	// Headers are the headers of the response in document order, as written.
	Headers []ResponseHeader
	// Frame is the full name of the message that the content schema is, when
	// it is one in the graph.
	Frame string
	// FrameSchema is the content schema as compact JSON, as written, when
	// Frame is not set.
	FrameSchema []byte
}

// ResponseHeader is one header of a response, as written.
type ResponseHeader struct {
	Name        string
	Description string
	Required    bool
	Deprecated  bool
	// Schema is the schema of the header as compact JSON, or nil.
	Schema []byte
}
