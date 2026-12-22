package openapi

import "testing"

// TestUpgradeSwagger is the 101 response of a Swagger 2.0 document: the header
// has the keywords of its schema itself, and the schema of the response is the
// frame.
func TestUpgradeSwagger(t *testing.T) {
	doc := `swagger: '2.0'
info: {title: Chat, version: 1.0.0}
paths:
  /rooms/{room}/stream:
    get:
      operationId: streamRoom
      parameters:
        - {name: room, in: path, required: true, type: string}
      responses:
        '101':
          description: Switching.
          headers:
            Upgrade: {type: string, enum: [websocket], description: the protocol}
          schema: {$ref: '#/definitions/Message'}
definitions:
  Message: {type: object, properties: {text: {type: string}}}
`
	up, out := upgradeOf(t, doc)
	want := `{"description":"Switching.","frame":"chat.v1.Message","headers":[{"description":"the protocol",` +
		`"name":"Upgrade","schema":{"enum":["websocket"],"type":"string"}}],"protocol":"websocket"}`
	if up != want || out != "google.protobuf.Empty" {
		t.Errorf("upgrade = %s\nwant      %s\noutput = %s", up, want, out)
	}
}

// TestUpgradeNotMessage keeps the schema as written when it is a reference to
// something that is no message, in OpenAPI 3.2 as in the others.
func TestUpgradeNotMessage(t *testing.T) {
	for _, version := range []string{"3.1.0", "3.2.0"} {
		t.Run(version, func(t *testing.T) {
			up, out := upgradeOf(t, chat(version, `        "101":
          content:
            application/json:
              schema: {$ref: "#/components/schemas/Frames"}`))
			if want := `{"frame_schema":{"$ref":"#/components/schemas/Frames"}}`; up != want || out != "google.protobuf.Empty" {
				t.Errorf("upgrade = %s, output = %s", up, out)
			}
		})
	}
}

// TestUpgradeOutput keeps the output that a 2xx response gives, and takes the
// frame from the JSON media type.
func TestUpgradeOutput(t *testing.T) {
	doc := chat("3.0.3", `        "101":
          content:
            text/plain: {schema: {type: string}}
            application/json: {schema: {$ref: "#/components/schemas/Message"}}
        "200":
          description: ok
          content: {application/json: {schema: {$ref: "#/components/schemas/Message"}}}`)
	_, diags, _ := compileText(t, "api.yaml", doc)
	if got := codes(diags); got[CodeKept] != 1 {
		t.Errorf("codes = %v", got)
	}
	noNote(t, diags, "switches protocols")
	up, out := upgradeOf(t, doc)
	if up != `{"frame":"chat.v1.Message"}` || out != "chat.v1.Message" {
		t.Errorf("upgrade = %s, output = %s", up, out)
	}
}
