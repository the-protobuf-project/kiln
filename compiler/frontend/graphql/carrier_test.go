package graphql

import (
	"fmt"
	"strings"
	"testing"
)

// repro43 and repro44 are the schemas of issues #43 and #44.
const repro43 = `type Zone { id: ID! httpRequests(limit: Int!, filter: ZoneFilter, tags: [String!], size: Int = 10): [Group!]! }
type Group { count: Int! }
input ZoneFilter { since: String }
type Viewer { zones(filter: ZoneFilter, first: Int, after: String): [Zone!]! }
type Query { viewer: Viewer! }`

const repro44 = `scalar DateTime @specifiedBy(url: "https://example.com/dt")
interface Node { id: ID! }
type Zone implements Node { id: ID! createdAt: DateTime! }
input ZoneFilter { since: DateTime }
union Hit = Zone
type Query { zone(id: ID!, filter: ZoneFilter, at: DateTime): Zone  hit: Hit }`

// intro44 says what repro44 says, as an introspection result.
const intro44 = `{"data":{"__schema":{"queryType":{"name":"Query"},"types":[
{"kind":"SCALAR","name":"DateTime","specifiedByURL":"https://example.com/dt"},
{"kind":"SCALAR","name":"ID"},
{"kind":"INTERFACE","name":"Node","fields":[{"name":"id","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"ID"}}}],"interfaces":[]},
{"kind":"OBJECT","name":"Zone","interfaces":[{"kind":"INTERFACE","name":"Node"}],"fields":[
 {"name":"id","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"ID"}}},
 {"name":"createdAt","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"DateTime"}}}]},
{"kind":"INPUT_OBJECT","name":"ZoneFilter","inputFields":[{"name":"since","type":{"kind":"SCALAR","name":"DateTime"}}]},
{"kind":"UNION","name":"Hit","possibleTypes":[{"kind":"OBJECT","name":"Zone"}]},
{"kind":"OBJECT","name":"Query","interfaces":[],"fields":[
 {"name":"zone","args":[
  {"name":"id","type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"ID"}}},
  {"name":"filter","type":{"kind":"INPUT_OBJECT","name":"ZoneFilter"}},
  {"name":"at","type":{"kind":"SCALAR","name":"DateTime"}}],"type":{"kind":"OBJECT","name":"Zone"}},
 {"name":"hit","args":[],"type":{"kind":"UNION","name":"Hit"}}]}],"directives":[]}}}`

// intro43 says what repro43 says, as an introspection result.
const intro43 = `{"data":{"__schema":{"queryType":{"name":"Query"},"types":[
{"kind":"SCALAR","name":"Int"},{"kind":"SCALAR","name":"ID"},{"kind":"SCALAR","name":"String"},
{"kind":"OBJECT","name":"Group","fields":[{"name":"count","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"Int"}}}]},
{"kind":"INPUT_OBJECT","name":"ZoneFilter","inputFields":[{"name":"since","type":{"kind":"SCALAR","name":"String"}}]},
{"kind":"OBJECT","name":"Zone","fields":[
 {"name":"id","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"ID"}}},
 {"name":"httpRequests","args":[
  {"name":"limit","type":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"Int"}}},
  {"name":"filter","type":{"kind":"INPUT_OBJECT","name":"ZoneFilter"}},
  {"name":"tags","type":{"kind":"LIST","ofType":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"String"}}}},
  {"name":"size","defaultValue":"10","type":{"kind":"SCALAR","name":"Int"}}],
  "type":{"kind":"NON_NULL","ofType":{"kind":"LIST","ofType":{"kind":"NON_NULL","ofType":{"kind":"OBJECT","name":"Group"}}}}}]},
{"kind":"OBJECT","name":"Viewer","fields":[{"name":"zones","args":[
  {"name":"filter","type":{"kind":"INPUT_OBJECT","name":"ZoneFilter"}},
  {"name":"first","type":{"kind":"SCALAR","name":"Int"}},
  {"name":"after","type":{"kind":"SCALAR","name":"String"}}],
  "type":{"kind":"NON_NULL","ofType":{"kind":"LIST","ofType":{"kind":"NON_NULL","ofType":{"kind":"OBJECT","name":"Zone"}}}}}]},
{"kind":"OBJECT","name":"Query","fields":[{"name":"viewer","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"OBJECT","name":"Viewer"}}}]}],"directives":[]}}}`

// arguments returns the names of the arguments that the node has.
func arguments(nodes map[string]map[string]any, name string) string {
	var out []string
	list, _ := nodes[name]["arguments"].([]any)
	for _, a := range list {
		out = append(out, a.(map[string]any)["name"].(string))
	}
	return strings.Join(out, ",")
}

// TestArguments checks the arguments of the fields below the root, from the
// schema and from the introspection result, and that no note is left.
func TestArguments(t *testing.T) {
	for file, text := range map[string]string{"schema.graphql": repro43, "schema.json": intro43} {
		nodes := members(t, file, text)
		if got := arguments(nodes, "in.Zone.http_requests"); got != "in.Zone.http_requests.limit,in.Zone.http_requests.filter,in.Zone.http_requests.tags,in.Zone.http_requests.size" {
			t.Errorf("%s: arguments = %s", file, got)
		}
		if got := arguments(nodes, "in.Viewer.zones"); got != "in.Viewer.zones.filter,in.Viewer.zones.first,in.Viewer.zones.after" {
			t.Errorf("%s: arguments = %s", file, got)
		}
		check(t, nodes, "in.Zone.http_requests.limit", "type=int32", "behavior=[required]", "number="+fmt.Sprint(nodes["in.Zone.http_requests.limit"]["number"]))
		check(t, nodes, "in.Zone.http_requests.filter", "json_name=filter")
		check(t, nodes, "in.Zone.http_requests.size", "default=10")
		check(t, nodes, "in.Zone.http_requests.tags", "cardinality=repeated")
		check(t, nodes, "in.Zone.id", "arguments")
		if _, there := nodes["in.ZoneRequest"]; there {
			t.Errorf("%s: a request for a field below the root", file)
		}
		_, diags, _ := compileText(t, file, text)
		for _, d := range diags {
			if strings.Contains(d.Message, "arguments of a field") {
				t.Errorf("%s: %v", file, d)
			}
		}
	}
}

// TestKindsAndScalars checks the kind of each type, what it implements and
// the custom scalars, from the schema and from the introspection result.
func TestKindsAndScalars(t *testing.T) {
	for file, text := range map[string]string{"schema.graphql": repro44, "schema.json": intro44} {
		nodes := members(t, file, text)
		check(t, nodes, "in.Node", "source_kind=interface")
		check(t, nodes, "in.Zone", "source_kind=object", "implements=[in.Node]")
		check(t, nodes, "in.ZoneFilter", "source_kind=input", "implements")
		check(t, nodes, "in.Hit", "source_kind=union")
		check(t, nodes, "in.ZoneRequest", "source_kind", "implements")
		check(t, nodes, "in.DateTime", "specified_by=https://example.com/dt", "source_name")
		check(t, nodes, "in.Zone.created_at", "type=string", "scalar_name=in.DateTime")
		check(t, nodes, "in.ZoneFilter.since", "scalar_name=in.DateTime")
		check(t, nodes, "in.ZoneRequest.at", "scalar_name=in.DateTime")
		check(t, nodes, "in.Zone.id", "scalar_name")
		check(t, nodes, "in.ZoneRequest.id", "scalar_name")
	}
}

// listArgs has arguments below the root that are lists of lists.
const listArgs = "type T { f(m: [[Int]], z: [[Z!]]): Int } input Z { id: ID } type Query { t: T }"

// plainArgs is listArgs without them.
const plainArgs = "type T { f: Int } input Z { id: ID } type Query { t: T }"

// introList makes an introspection result of listArgs, with args as the
// arguments of T.f.
func introList(args string) string {
	return `{"data":{"__schema":{"queryType":{"name":"Query"},"types":[
{"kind":"SCALAR","name":"Int"},{"kind":"SCALAR","name":"ID"},
{"kind":"INPUT_OBJECT","name":"Z","inputFields":[{"name":"id","type":{"kind":"SCALAR","name":"ID"}}]},
{"kind":"OBJECT","name":"T","fields":[{"name":"f","args":[` + args + `],"type":{"kind":"SCALAR","name":"Int"}}]},
{"kind":"OBJECT","name":"Query","fields":[{"name":"t","args":[],"type":{"kind":"OBJECT","name":"T"}}]}],"directives":[]}}}`
}

// introListArgs are the arguments of listArgs, as an introspection result.
const introListArgs = `
 {"name":"m","type":{"kind":"LIST","ofType":{"kind":"LIST","ofType":{"kind":"SCALAR","name":"Int"}}}},
 {"name":"z","type":{"kind":"LIST","ofType":{"kind":"LIST","ofType":{"kind":"NON_NULL","ofType":{"kind":"INPUT_OBJECT","name":"Z"}}}}}`

// TestListOfListsArgument checks that an argument below the root makes no
// message, is one repeated field, and is reported as dropped once for both.
func TestListOfListsArgument(t *testing.T) {
	for file, pair := range map[string][2]string{
		"schema.graphql": {listArgs, plainArgs},
		"schema.json":    {introList(introListArgs), introList("")},
	} {
		res, diags, err := compileText(t, file, pair[0])
		if err != nil {
			t.Fatalf("%s: %v %v", file, err, diags)
		}
		base, _, _ := compileText(t, file, pair[1])
		names := func(r *Result) string {
			var out []string
			for _, m := range r.Module.Messages {
				out = append(out, m.Name)
			}
			return strings.Join(out, ",")
		}
		if got, want := names(res), names(base); got != want {
			t.Errorf("%s: messages = %s, want %s", file, got, want)
		}
		nodes := members(t, file, pair[0])
		check(t, nodes, "in.T.f.m", "type=int32", "cardinality=repeated")
		check(t, nodes, "in.T.f.z", "type=message", "cardinality=repeated", "type_name=in.Z")
		n := 0
		for _, d := range diags {
			if strings.Contains(d.Message, "a list of lists in an argument") {
				n++
				if !strings.Contains(fmt.Sprint(d.Notes), "2 places") {
					t.Errorf("%s: notes = %v, want 2 places", file, d.Notes)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s: %d notes, want one", file, n)
		}
	}
}
