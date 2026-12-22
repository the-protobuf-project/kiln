package openapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	irtext "github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// chat returns a document of version v with one operation, whose responses are
// the lines given, and a schema Message.
func chat(version, responses string) string {
	return "openapi: " + version + `
info: {title: Chat, version: 1.0.0}
paths:
  /rooms/{room}/stream:
    get:
      operationId: streamRoom
      parameters:
        - {name: room, in: path, required: true, schema: {type: string}}
      responses:
` + responses + `
components:
  headers:
    Version: {description: the version, required: true, deprecated: true, schema: {type: integer}}
  schemas:
    Message:
      type: object
      properties:
        text: {type: string}
    Frames: {type: array, items: {type: string}}
`
}

// codes returns how often each code is reported.
func codes(diags []diag.Diagnostic) map[string]int {
	out := map[string]int{}
	for _, d := range diags {
		out[d.Code]++
	}
	return out
}

// upgradeOf returns the upgrade of the method StreamRoom as JSON, and its output.
func upgradeOf(t *testing.T, doc string) (upgrade, output string) {
	t.Helper()
	const method = "chat.v1.DefaultService.StreamRoom"
	n := members(t, "api.yaml", doc)[method]
	if n == nil {
		t.Fatalf("no %s", method)
	}
	if v, ok := n["upgrade"]; ok {
		upgrade = js(v)
	}
	return upgrade, fmt.Sprint(n["output"])
}

// TestUpgradeRef is issue 42: the 101 response is kept as the upgrade of the
// method, and its output and streaming do not change.
func TestUpgradeRef(t *testing.T) {
	doc := chat("3.0.3", `        "101":
          description: Switching to a WebSocket; each frame is a Message.
          content:
            application/json:
              schema: {$ref: "#/components/schemas/Message"}`)
	_, diags, _ := compileText(t, "api.yaml", doc)
	if got := codes(diags); got[CodeKept] != 1 {
		t.Errorf("codes = %v\n%s", got, notes(diags))
	}
	noNote(t, diags, "switches protocols", "is an error")
	up, out := upgradeOf(t, doc)
	want := `{"description":"Switching to a WebSocket; each frame is a Message.","frame":"chat.v1.Message"}`
	if up != want || out != "google.protobuf.Empty" {
		t.Errorf("upgrade = %s, output = %s", up, out)
	}
	nodes := members(t, "api.yaml", doc)
	check(t, nodes, "chat.v1.DefaultService.StreamRoom", "server_streaming", "client_streaming")
}

// TestUpgradeInline keeps an inline frame as written, and the headers as
// written, in document order, with a $ref resolved.
func TestUpgradeInline(t *testing.T) {
	doc := chat("3.1.0", `        "101":
          description: Switching.
          headers:
            Sec-WebSocket-Accept: {description: the key, schema: {type: string}}
            X-Version: {$ref: "#/components/headers/Version"}
          content:
            application/json:
              schema: {type: object, properties: {text: {type: string}}}
        "200":
          description: ok`)
	up, out := upgradeOf(t, doc)
	want := `{"description":"Switching.","frame_schema":{"properties":{"text":{"type":"string"}},"type":"object"},` +
		`"headers":[{"description":"the key","name":"Sec-WebSocket-Accept","schema":{"type":"string"}},` +
		`{"deprecated":true,"description":"the version","name":"X-Version","required":true,"schema":{"type":"integer"}}],` +
		`"protocol":"websocket"}`
	if up != want || out != "google.protobuf.Empty" {
		t.Errorf("upgrade = %s\nwant      %s\noutput = %s", up, want, out)
	}
	if strings.Contains(up, "chat.v1.") {
		t.Error("an inline schema made a node")
	}
}

// TestUpgradeProtocol is the rule for the protocol: only what the document
// states, never what a description says.
func TestUpgradeProtocol(t *testing.T) {
	for _, tc := range []struct{ name, headers, want string }{
		{"enum", "Upgrade: {schema: {type: string, enum: [WebSocket]}}", "websocket"},
		{"const", "upgrade: {schema: {const: H2C}}", "h2c"},
		{"default", "UPGRADE: {schema: {type: string, default: WebSocket}}", "websocket"},
		{"upgrade wins", "{Sec-WebSocket-Accept: {schema: {type: string}}, Upgrade: {schema: {const: TLS/1.2}}}", "tls/1.2"},
		{"accept", "sec-websocket-accept: {schema: {type: string}}", "websocket"},
		{"protocol", "Sec-WebSocket-Protocol: {schema: {type: string}}", "websocket"},
		{"extensions", "SEC-WEBSOCKET-EXTENSIONS: {schema: {type: string}}", "websocket"},
		{"two values", "Upgrade: {schema: {type: string, enum: [a, b]}}", ""},
		{"no value", "Upgrade: {schema: {type: string}}", ""},
		{"other header", "X-Upgrade: {schema: {type: string, const: websocket}}", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			headers := tc.headers
			if !strings.HasPrefix(headers, "{") {
				headers = "{" + headers + "}"
			}
			up, _ := upgradeOf(t, chat("3.0.3", `        "101": {description: Switching to a WebSocket, headers: `+headers+"}"))
			if got := strings.Contains(up, `"protocol":"`+tc.want+`"`); got != (tc.want != "") || tc.want == "" && strings.Contains(up, "protocol") {
				t.Errorf("upgrade = %s, want protocol %q", up, tc.want)
			}
		})
	}
	up, _ := upgradeOf(t, chat("3.0.3", `        "101": {description: Switching to a WebSocket}`))
	if up != `{"description":"Switching to a WebSocket"}` {
		t.Errorf("prose gave %s", up)
	}
}

// TestUpgradeSame checks that what is not in the ir-json is what it was: the
// text form is that of the same document without its 101 response, and the
// other 1xx responses are dropped as before.
func TestUpgradeSame(t *testing.T) {
	printed := func(doc string) (string, []diag.Diagnostic) {
		res, diags, _ := compileText(t, "api.yaml", doc)
		return irtext.Print(res.Module), diags
	}
	with, _ := printed(chat("3.0.3", `        "101": {description: Switching, content: {application/json: {schema: {$ref: "#/components/schemas/Message"}}}}`))
	without, _ := printed(chat("3.0.3", `        "404": {description: none}`))
	if with != without {
		t.Errorf("the text form changes:\n%s\n%s", with, without)
	}
	_, diags := printed(chat("3.0.3", `        "103": {description: Early hints}`))
	if got := notes(diags); !strings.Contains(got, "a response that switches protocols") || codes(diags)[CodeKept] != 0 {
		t.Errorf("103: %s", got)
	}
}
