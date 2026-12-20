package openapi

import (
	"strings"
	"testing"
)

// contains reports whether s has sub.
func contains(s, sub string) bool { return strings.Contains(s, sub) }

// extNames returns the names of the "x-" keys of a node, in order.
func extNames(n map[string]any) string {
	var out []string
	list, _ := n["source_extensions"].([]any)
	for _, x := range list {
		out = append(out, x.(map[string]any)["name"].(string))
	}
	return strings.Join(out, " ")
}

// file returns the file node that the document makes.
func file(t *testing.T, doc string) map[string]any {
	t.Helper()
	return members(t, "api.yaml", doc)["api.yaml"]
}

// TestServers is the repro of issue 47: every server is in the file, and the
// HTTP rule and the host stay as they are.
func TestServers(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
servers:
  - url: 'https://{region}.example.com/base/v1'
    description: main
    variables: {region: {default: api, enum: [api, eu], description: where}}
  - {url: 'https://eu.example.com/base/v1'}
paths:
  /rooms:
    get:
      operationId: listRooms
      responses:
        '204': {description: ok}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "a server after the first", "variables")
	want := `[{"description":"main","url":"https://{region}.example.com/base/v1","variables":[{"default":"api","description":"where","enum":["api","eu"],"name":"region"}]},{"url":"https://eu.example.com/base/v1"}]`
	if got := js(file(t, doc)["servers"]); got != want {
		t.Errorf("servers = %s", got)
	}
}

// TestSecurity is the repro of issue 48: the schemes, with their flows and
// scopes, and the alternatives in effect of each method.
func TestSecurity(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
security: [{oauth: [read]}]
paths:
  /rooms:
    get:
      operationId: listRooms
      security: [{oauth: [read, write]}, {}, {key: []}]
      responses: {'204': {description: ok}}
  /open:
    get:
      operationId: open
      security: []
      responses: {'204': {description: ok}}
  /inherit:
    get:
      operationId: inherit
      responses: {'204': {description: ok}}
components:
  securitySchemes:
    oauth:
      type: oauth2
      flows: {clientCredentials: {tokenUrl: 'https://example.com/token', scopes: {read: Read., write: Write.}}}
    key: {type: apiKey, in: header, name: X-Key}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "security")
	want := `[{"flows":[{"flow":"clientCredentials","scopes":[{"description":"Read.","name":"read"},{"description":"Write.","name":"write"}],"token_url":"https://example.com/token"}],"name":"oauth","type":"oauth2"},{"location":"header","name":"key","parameter_name":"X-Key","type":"apiKey"}]`
	if got := js(file(t, doc)["security_schemes"]); got != want {
		t.Errorf("security_schemes = %s", got)
	}
	nodes := members(t, "api.yaml", doc)
	for name, want := range map[string]string{
		"ListRooms": `[{"schemes":[{"name":"oauth","scopes":["read","write"]}]},{},{"schemes":[{"name":"key"}]}]`,
		"Open":      "",
		"Inherit":   `[{"schemes":[{"name":"oauth","scopes":["read"]}]}]`,
	} {
		got := ""
		if v, ok := nodes["repro.v1.DefaultService."+name]["security"]; ok {
			got = js(v)
		}
		if got != want {
			t.Errorf("%s: security = %s, want %s", name, got, want)
		}
	}
}

// TestExtensions is the repro of issue 49: the "x-" keys are on the node they
// are written on, in order, as compact JSON; those with no node keep the note.
func TestExtensions(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
tags: [{name: rooms, x-icon: door}]
x-tagGroups: [{name: Messaging, tags: [rooms]}]
x-b: {k: [1, 0x1F, .5, 1_000, .inf, 'true', true, null, "<&>"]}
paths:
  /rooms/{id}:
    x-lost-path: 1
    get:
      operationId: getRoom
      tags: [rooms]
      x-websocket: true
      parameters: [{name: id, in: path, required: true, schema: {type: string}, x-p: 1}]
      responses:
        '200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/Room'}}}}
components:
  schemas:
    Room:
      type: object
      x-room: [a]
      properties:
        id: {type: string, x-immutable: true, x-second: 2}
        kind: {type: string, enum: [a, b], x-enum-varnames: [Alpha, Beta]}
        names: {type: array, items: {type: string, x-lost-item: 1}}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "x-tagGroups", "x-websocket", "x-immutable", "x-enum-varnames", "x-icon", "x-room", "x-p ")
	for _, lost := range []string{"x-lost-path of a path", "x-lost-item of a schema"} {
		if got := notes(diags); !contains(got, lost) {
			t.Errorf("no note %q in:\n%s", lost, got)
		}
	}
	nodes := members(t, "api.yaml", doc)
	names := func(n string) string { return extNames(nodes[n]) }
	for node, want := range map[string]string{
		"api.yaml":                      "x-tagGroups x-b",
		"repro.v1.RoomsService":         "x-icon",
		"repro.v1.RoomsService.GetRoom": "x-websocket",
		"repro.v1.GetRoomRequest.id":    "x-p",
		"repro.v1.Room":                 "x-room",
		"repro.v1.Room.id":              "x-immutable x-second",
		"repro.v1.Room.kind":            "x-enum-varnames",
		"repro.v1.Room.names":           "",
		"repro.v1.GetRoomRequest":       "",
	} {
		if got := names(node); got != want {
			t.Errorf("%s: extensions %q, want %q", node, got, want)
		}
	}
	if got := js(nodes["api.yaml"]["source_extensions"].([]any)[1].(map[string]any)["value"]); got != `{"k":[1,31,0.5,1000,".inf","true",true,null,"<&>"]}` {
		t.Errorf("x-b = %s", got)
	}
}
