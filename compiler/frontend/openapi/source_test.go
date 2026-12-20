package openapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir/export"
)

// members compiles text as the only document and returns the nodes of its
// ir-json by name, each as the members written.
func members(t *testing.T, name, text string) map[string]map[string]any {
	t.Helper()
	res, diags, err := compileText(t, name, text)
	if err != nil {
		t.Fatalf("%v %v", err, diags)
	}
	data, err := export.JSON(res.Module, nil)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if n, ok := v["name"].(string); ok {
				out[n] = v
			}
			for _, x := range v {
				walk(x)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(doc)
	return out
}

// check says what a node of the members must have: each want is "key=value",
// and "key" alone says the key is not there.
func check(t *testing.T, nodes map[string]map[string]any, name string, want ...string) {
	t.Helper()
	n := nodes[name]
	if n == nil {
		t.Errorf("%s: not in the ir-json", name)
		return
	}
	for _, w := range want {
		key, value, has := strings.Cut(w, "=")
		got, there := n[key]
		switch {
		case !has && there:
			t.Errorf("%s: has %s = %v, want none", name, key, got)
		case has && fmt.Sprint(got) != value:
			t.Errorf("%s: %s = %v, want %s", name, key, got, value)
		}
	}
}

// TestSourceNames is the repro of issue 45: the operationId, the tag and the
// path as written are in the ir-json, and what is the same as the name is not.
func TestSourceNames(t *testing.T) {
	nodes := members(t, "api.yaml", `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
servers: [{url: 'https://api.example.com/base/v1'}]
paths:
  /rooms/{roomId}/live:
    get:
      operationId: rooms/join-live
      tags: [rooms]
      parameters:
        - {name: roomId, in: path, required: true, schema: {type: string}}
        - {name: page_size, in: query, schema: {type: integer}}
      responses:
        '204': {description: ok}
  /pets:
    get:
      operationId: ListPets
      tags: [PetsService]
      responses:
        '204': {description: ok}
components:
  schemas:
    room_state: {type: string, enum: [in-progress, DONE]}
    Pet: {type: object, properties: {tag_name: {type: string}, id: {type: string}}}
`)
	check(t, nodes, "repro.v1.RoomsService.RoomsJoinLive", "source_name=rooms/join-live", "source_path=/rooms/{roomId}/live")
	check(t, nodes, "repro.v1.RoomsService", "source_name=rooms")
	check(t, nodes, "repro.v1.PetsService.ListPets", "source_name", "source_path=/pets")
	check(t, nodes, "repro.v1.PetsService", "source_name")
	check(t, nodes, "repro.v1.RoomsJoinLiveRequest.room_id", "source_name=roomId")
	check(t, nodes, "repro.v1.RoomsJoinLiveRequest.page_size", "source_name")
	check(t, nodes, "repro.v1.RoomState", "source_name=room_state")
	check(t, nodes, "repro.v1.ROOM_STATE_IN_PROGRESS", "source_name=in-progress")
	check(t, nodes, "repro.v1.Pet", "source_name")
	check(t, nodes, "repro.v1.Pet.tag_name", "source_name")
}

// TestSynthetic is the repro of issue 54: the request and the response that
// kiln makes are marked, and a schema that has the same name is not.
func TestSynthetic(t *testing.T) {
	nodes := members(t, "api.yaml", `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths:
  /rooms:
    get:
      operationId: listRooms
      parameters: [{name: q, in: query, schema: {type: string}}]
      responses:
        '200': {description: ok, content: {application/json: {schema: {type: array, items: {$ref: '#/components/schemas/ListRoomsRequest'}}}}}
components:
  schemas:
    ListRoomsRequest: {type: object, properties: {x: {type: string}}}
`)
	check(t, nodes, "repro.v1.ListRoomsHttpRequest", "synthetic=true", "source_name")
	check(t, nodes, "repro.v1.ListRoomsResponse", "synthetic=true", "source_name")
	check(t, nodes, "repro.v1.ListRoomsRequest", "synthetic", "source_name")
}
