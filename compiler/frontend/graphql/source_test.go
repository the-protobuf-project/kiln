package graphql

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

const sourceSchema = `
schema { query: Query  mutation: Mutation }
type Query { zone(zone_id: ID!): Zone!  rooms: [Room!]!  listUsers: [User!]! }
type Mutation { createUser(name: String!): User! }
type Zone { id: ID! }
type Room { id: ID! }
type User_Profile { display_name: String }
type User { id: ID! profile: User_Profile }
enum room_state { in_progress DONE }
type ListUsersRequest { x: String }
`

// TestSourceNames checks the ir-json of a schema: the root type, the root
// field, and the names of types, fields and values as written.
func TestSourceNames(t *testing.T) {
	nodes := members(t, "schema.graphql", sourceSchema)
	check(t, nodes, "in.QueryService", "source_name=Query")
	check(t, nodes, "in.QueryService.Zone", "source_name=zone")
	check(t, nodes, "in.QueryService.ListUsers", "source_name=listUsers")
	check(t, nodes, "in.MutationService.CreateUser", "source_name=createUser")
	check(t, nodes, "in.ZoneRequest.zone_id", "source_name")
	check(t, nodes, "in.UserProfile", "source_name=User_Profile")
	check(t, nodes, "in.UserProfile.display_name", "source_name")
	check(t, nodes, "in.User", "source_name")
	check(t, nodes, "in.RoomState", "source_name=room_state")
}

// TestSynthetic checks that the request and the response that kiln makes are
// marked, and a type that has the name of one is not.
func TestSynthetic(t *testing.T) {
	nodes := members(t, "schema.graphql", sourceSchema)
	check(t, nodes, "in.ZoneRequest", "synthetic=true", "source_name")
	check(t, nodes, "in.RoomsRequest", "synthetic=true", "source_name")
	check(t, nodes, "in.RoomsResponse", "synthetic=true", "source_name")
	check(t, nodes, "in.CreateUserRequest", "synthetic=true")
	check(t, nodes, "in.Zone", "synthetic", "source_name")
	check(t, nodes, "in.ListUsersRequest_2", "synthetic=true", "source_name")
	check(t, nodes, "in.ListUsersRequest", "synthetic", "source_name")
}
