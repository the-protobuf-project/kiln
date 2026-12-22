package openapi

import (
	"strings"
	"testing"
)

// withOuter returns chat with the schemas Outer, which has an inline object
// property inner, and the protocols Protocol and H2C.
func withOuter(version, responses string) string {
	return strings.Replace(chat(version, responses), "    Frames:", `    Outer:
      type: object
      properties:
        inner: {type: object, properties: {text: {type: string}}}
    Protocol: {type: string}
    H2C: {type: string, const: h2c}
    Frames:`, 1)
}

// TestUpgradeKeepsNames resolves a frame, and the schema of an Upgrade header,
// that refer into a schema: the message that is inside Outer stays there, and
// the frame is that message.
func TestUpgradeKeepsNames(t *testing.T) {
	const inner = "#/components/schemas/Outer/properties/inner"
	for _, tc := range []struct{ name, responses, want string }{
		{"frame", `        "101":
          content: {application/json: {schema: {$ref: "` + inner + `"}}}`, `{"frame":"chat.v1.Outer.Inner"}`},
		{"header", `        "101":
          headers: {Upgrade: {schema: {$ref: "` + inner + `"}}}`, `{"headers":[{"name":"Upgrade","schema":{"$ref":"` + inner + `"}}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := withOuter("3.1.0", tc.responses)
			nodes := members(t, "api.yaml", doc)
			if nodes["chat.v1.Outer.Inner"] == nil || nodes["chat.v1.Inner"] != nil {
				t.Errorf("Outer.Inner moved: Outer.Inner=%v, Inner=%v", nodes["chat.v1.Outer.Inner"] != nil, nodes["chat.v1.Inner"] != nil)
			}
			if up, _ := upgradeOf(t, doc); up != tc.want {
				t.Errorf("upgrade = %s, want %s", up, tc.want)
			}
		})
	}
}

// TestUpgradeProtocolRef takes the protocol from beside a $ref and from the
// schema that it refers to, in OpenAPI 3.1.
func TestUpgradeProtocolRef(t *testing.T) {
	for _, tc := range []struct{ name, schema, want string }{
		{"const beside", `{$ref: "#/components/schemas/Protocol", const: H2C}`, "h2c"},
		{"enum beside", `{$ref: "#/components/schemas/Protocol", enum: [TLS/1.2]}`, "tls/1.2"},
		{"default beside", `{$ref: "#/components/schemas/Protocol", default: websocket}`, "websocket"},
		{"referred", `{$ref: "#/components/schemas/H2C"}`, "h2c"},
		{"neither", `{$ref: "#/components/schemas/Protocol"}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			up, _ := upgradeOf(t, withOuter("3.1.0", `        "101": {headers: {Upgrade: {schema: `+tc.schema+"}}}"))
			if got := strings.Contains(up, `"protocol":"`+tc.want+`"`); tc.want == "" && strings.Contains(up, `"protocol":`) || tc.want != "" && !got {
				t.Errorf("upgrade = %s, want protocol %q", up, tc.want)
			}
		})
	}
}
