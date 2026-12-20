package openapi

import "testing"

// TestFormatNullable is the repro of issue 51: a field keeps its format as
// written and says that it may be null, and the notes are gone.
func TestFormatNullable(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths:
  /things:
    get:
      operationId: listThings
      parameters: [{name: q, in: query, schema: {type: string, format: email}}]
      responses:
        '200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/Thing'}}}}
components:
  schemas:
    Thing:
      type: object
      properties:
        id: {type: string, format: uuid}
        site: {type: string, format: uri}
        day: {type: string, format: date}
        at: {type: string, format: date-time}
        count: {type: integer, format: int64}
        note: {type: [string, 'null']}
        maybe: {anyOf: [{type: string, format: hostname}, {type: 'null'}]}
        ids: {type: array, items: {type: string, format: uuid}}
        plain: {type: string}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "the format", "null as something else")
	nodes := members(t, "api.yaml", doc)
	check(t, nodes, "repro.v1.ListThingsRequest.q", "format=email", "nullable")
	check(t, nodes, "repro.v1.Thing.id", "format=uuid", "nullable")
	check(t, nodes, "repro.v1.Thing.site", "format=uri")
	check(t, nodes, "repro.v1.Thing.day", "format=date")
	check(t, nodes, "repro.v1.Thing.at", "format=date-time")
	check(t, nodes, "repro.v1.Thing.count", "format=int64")
	check(t, nodes, "repro.v1.Thing.note", "format", "nullable=true")
	check(t, nodes, "repro.v1.Thing.maybe", "format=hostname", "nullable=true")
	check(t, nodes, "repro.v1.Thing.ids", "format=uuid", "nullable")
	check(t, nodes, "repro.v1.Thing.plain", "format", "nullable")
}

// TestNullable30 is nullable of OpenAPI 3.0, on a property, a parameter and a
// schema that a property refers to.
func TestNullable30(t *testing.T) {
	const doc = `openapi: 3.0.3
info: {title: Repro, version: 1.0.0}
paths:
  /things:
    get:
      operationId: listThings
      parameters: [{name: q, in: query, schema: {type: string, nullable: true}}]
      responses:
        '204': {description: ok}
components:
  schemas:
    Name: {type: string, nullable: true}
    Thing:
      type: object
      properties:
        a: {type: string, nullable: true}
        b: {type: string, nullable: false}
        c: {$ref: '#/components/schemas/Name'}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "null as something else")
	nodes := members(t, "api.yaml", doc)
	check(t, nodes, "repro.v1.ListThingsRequest.q", "nullable=true")
	check(t, nodes, "repro.v1.Thing.a", "nullable=true")
	check(t, nodes, "repro.v1.Thing.b", "nullable")
	check(t, nodes, "repro.v1.Thing.c", "nullable=true")
}

// TestFormatWithoutField is a format that no field can hold: its note stays.
func TestFormatWithoutField(t *testing.T) {
	_, diags, _ := compileText(t, "api.yaml", `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths:
  /things:
    get:
      operationId: listThings
      responses:
        '200': {description: ok, content: {application/json: {schema: {type: object, additionalProperties: {type: string, format: uuid}}}}}
`)
	if got := notes(diags); !contains(got, "the format uuid") {
		t.Errorf("notes:\n%s", got)
	}
}

// TestDiscriminator is the repro of issue 52: the oneof has the property and
// the value of each branch, from the mapping or else the name of the schema.
func TestDiscriminator(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths:
  /pets/{id}:
    get:
      operationId: getPet
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses:
        '200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/Pet'}}}}
components:
  schemas:
    Pet:
      oneOf: [{$ref: '#/components/schemas/Cat'}, {$ref: '#/components/schemas/Dog'}]
      discriminator: {propertyName: petType, mapping: {cat: '#/components/schemas/Cat', dog: Dog, bird: '#/components/schemas/Bird'}}
    Fish:
      anyOf: [{$ref: '#/components/schemas/Cat'}, {$ref: '#/components/schemas/Dog'}]
      discriminator: {propertyName: petType}
    Cat: {type: object, required: [petType], properties: {petType: {type: string}, purr: {type: boolean}}}
    Dog: {type: object, required: [petType], properties: {petType: {type: string}, bark: {type: boolean}}}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "a discriminator, which")
	if got := notes(diags); !contains(got, "a discriminator mapping that names no branch") {
		t.Errorf("notes:\n%s", got)
	}
	res, _, _ := compileText(t, "api.yaml", doc)
	oneof := func(msg string) string {
		r, _ := res.Module.Lookup(msg)
		return js(res.Module.Messages[r.Index].Oneofs[0].Discriminator)
	}
	if got, want := oneof("repro.v1.Pet"), `{"Property":"petType","Mapping":[{"Value":"cat","Field":"cat"},{"Value":"dog","Field":"dog"}]}`; got != want {
		t.Errorf("Pet = %s", got)
	}
	if got, want := oneof("repro.v1.Fish"), `{"Property":"petType","Mapping":[{"Value":"Cat","Field":"cat"},{"Value":"Dog","Field":"dog"}]}`; got != want {
		t.Errorf("Fish = %s", got)
	}
	nodes := members(t, "api.yaml", doc)
	pet, _ := nodes["repro.v1.Pet"]["oneofs"].([]any)
	if len(pet) != 1 || js(pet[0]) != `{"discriminator":{"mapping":[{"field":"cat","value":"cat"},{"field":"dog","value":"dog"}],"property":"petType"},"name":"one_of"}` {
		t.Errorf("oneofs = %s", js(pet))
	}
}

// TestSummaryInfo is the repro of issue 53: summary and description apart,
// and the info of the file as written.
func TestSummaryInfo(t *testing.T) {
	const doc = `openapi: 3.1.0
info:
  title: Pet Store
  version: '1.4.2'
  summary: A store.
  description: About the store.
  termsOfService: https://example.com/terms
  contact: {name: Help, url: 'https://example.com', email: help@example.com}
  license: {name: Apache 2.0, identifier: Apache-2.0, url: 'https://example.com/license'}
paths:
  /rooms:
    get:
      operationId: listRooms
      summary: Join live.
      description: Long text.
      responses:
        '204': {description: ok}
`
	_, diags, _ := compileText(t, "api.yaml", doc)
	noNote(t, diags, "contact", "license", "termsOfService")
	nodes := members(t, "api.yaml", doc)
	check(t, nodes, "pet_store.v1.DefaultService.ListRooms", "summary=Join live.", "description=Long text.", "doc")
	want := `{"contact":{"email":"help@example.com","name":"Help","url":"https://example.com"},"description":"About the store.","license":{"identifier":"Apache-2.0","name":"Apache 2.0","url":"https://example.com/license"},"summary":"A store.","terms_of_service":"https://example.com/terms","title":"Pet Store","version":"1.4.2"}`
	if got := js(nodes["api.yaml"]["info"]); got != want {
		t.Errorf("info = %s", got)
	}
}
