package openapi

import (
	"strings"
	"testing"
)

// TestLostFormat is a format that a map value, a nested list item and a union
// have no place for: it keeps its note, though a field has the same schema.
func TestLostFormat(t *testing.T) {
	const head = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths: {}
components:
  schemas:
    Email: {type: string, format: email}
`
	const held = `    Thing: {type: object, properties: {mail: {$ref: '#/components/schemas/Email'}, mails: {type: array, items: {$ref: '#/components/schemas/Email'}}}}
`
	const e = "{$ref: '#/components/schemas/Email'}"
	lost := map[string]string{
		"map":  "{type: object, additionalProperties: " + e + "}",
		"grid": "{type: array, items: {type: array, items: " + e + "}}",
		"one":  "{oneOf: [" + e + ", {type: string, format: uri}]}",
	}
	for name, schema := range lost {
		_, diags, _ := compileText(t, "api.yaml", head+held+"    Other: {type: object, properties: {x: "+schema+"}}\n")
		if got := notes(diags); strings.Count(got, "the format email") != 1 {
			t.Errorf("%s: notes:\n%s", name, got)
		}
	}
	_, diags, _ := compileText(t, "api.yaml", head+held)
	noNote(t, diags, "the format")
}

// TestLostDiscriminator is a message with two unions, one of which cannot be
// told apart: the discriminator of the other is kept or reported.
func TestLostDiscriminator(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: Repro, version: '1.0.0'}
paths: {}
components:
  schemas:
    Box: {type: object, properties: {id: {type: string}}, oneOf: [{$ref: '#/components/schemas/Cat'}, {$ref: '#/components/schemas/Dog'}], discriminator: {propertyName: kind}, allOf: [{anyOf: [{type: object, properties: {a: {type: string}}}, {type: object, properties: {a: {type: string}, b: {type: string}}}]}]}
    Cat: {type: object, required: [kind], properties: {kind: {type: string}}}
    Dog: {type: object, required: [kind], properties: {kind: {type: string}, bark: {type: boolean}}}
`
	res, diags, _ := compileText(t, "api.yaml", doc)
	r, _ := res.Module.Lookup("repro.v1.Box")
	got, oneofs := notes(diags), res.Module.Messages[r.Index].Oneofs
	kept := len(oneofs) > 0 && oneofs[0].Discriminator != nil
	if !kept && strings.Count(got, "a discriminator, which") != 1 {
		t.Errorf("a discriminator is lost in silence:\n%s", got)
	}
}
