package openapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// js returns v as compact JSON, with the keys sorted.
func js(v any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return strings.TrimSpace(b.String())
}

// notes returns the messages of the diagnostics, one string.
func notes(diags []diag.Diagnostic) string {
	var out []string
	for _, d := range diags {
		out = append(out, d.Message)
	}
	return strings.Join(out, "\n")
}

// noNote fails when a diagnostic says what it should not.
func noNote(t *testing.T, diags []diag.Diagnostic, words ...string) {
	t.Helper()
	for _, w := range words {
		if strings.Contains(notes(diags), w) {
			t.Errorf("a note says %q:\n%s", w, notes(diags))
		}
	}
}

// TestParameterLocation is the repro of issue 46: a field made of a parameter
// says where it is sent, and the note about the difference is gone.
func TestParameterLocation(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths:
  /rooms/{roomId}:
    get:
      operationId: getRoom
      parameters:
        - {name: roomId, in: path, required: true, schema: {type: string}}
        - {name: X-Trace, in: header, schema: {type: string}}
        - {name: sid, in: cookie, schema: {type: string}}
        - {name: q, in: query, schema: {type: string}}
      responses:
        '204': {description: ok}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "difference between")
	nodes := members(t, "api.yaml", doc)
	const req = "repro.v1.GetRoomRequest."
	check(t, nodes, req+"room_id", "location=path", "source_name=roomId")
	check(t, nodes, req+"x_trace", "location=header", "source_name=X-Trace")
	check(t, nodes, req+"sid", "location=cookie")
	check(t, nodes, req+"q", "location=query")
	check(t, nodes, "repro.v1.GetRoomRequest", "location")
}

// TestTags is the repro of issue 50: a method has all its tags, the first one
// picks the service, and the note is gone.
func TestTags(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
tags: [{name: rooms}, {name: chat}]
paths:
  /rooms/{id}/messages:
    get:
      operationId: listRoomMessages
      tags: [rooms, chat]
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses:
        '204': {description: ok}
  /other:
    get:
      operationId: other
      responses:
        '204': {description: ok}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "a tag after the first")
	nodes := members(t, "api.yaml", doc)
	if got := js(nodes["repro.v1.RoomsService.ListRoomMessages"]["tags"]); got != `["rooms","chat"]` {
		t.Errorf("tags = %s", got)
	}
	check(t, nodes, "repro.v1.DefaultService.Other", "tags")
}

// TestInformational is issue 42, in part: a 101 response is no error, and is
// kept as the upgrade of the method, which keeps its shape.
func TestInformational(t *testing.T) {
	const doc = `openapi: 3.0.3
info: {title: Chat, version: 1.0.0}
paths:
  /rooms/{room}/stream:
    get:
      operationId: streamRoom
      parameters:
        - {name: room, in: path, required: true, schema: {type: string}}
      responses:
        "101":
          description: Switching to a WebSocket.
          content: {application/json: {schema: {type: object, properties: {text: {type: string}}}}}
        "404": {description: none}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	if got := notes(diags); !strings.Contains(got, "the 101 response is kept") || strings.Contains(got, "switches protocols") || strings.Count(got, "a response that is an error") != 1 {
		t.Errorf("notes:\n%s", got)
	}
	nodes := members(t, "api.yaml", doc)
	check(t, nodes, "chat.v1.DefaultService.StreamRoom", "output=google.protobuf.Empty", "server_streaming")
	if got := js(nodes["chat.v1.DefaultService.StreamRoom"]["upgrade"]); !strings.Contains(got, `"frame_schema":`) {
		t.Errorf("upgrade = %s", got)
	}
}
