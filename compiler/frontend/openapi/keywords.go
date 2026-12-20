package openapi

import "strings"

// What is in these sets is in the graph, says how to read the document, or is
// reported by the code that reads it. A key that is in none is reported as
// dropped.

var documentKeys = keys("openapi info servers paths components tags security")

var infoKeys = keys("title version description summary termsOfService contact license")

var componentKeys = keys("schemas parameters requestBodies responses securitySchemes")

// componentKeys32 is componentKeys with what OpenAPI 3.2 adds.
var componentKeys32 = keys("schemas parameters requestBodies responses securitySchemes mediaTypes")

var tagKeys = keys("name description")

var serverKeys = keys("url description variables")

var pathKeys = keys("$ref summary description servers parameters get put post delete options head patch trace")

// pathKeys32 is pathKeys with what OpenAPI 3.2 adds.
var pathKeys32 = keys("$ref summary description servers parameters get put post delete options head patch trace query additionalOperations")

var operationKeys = keys("tags summary description operationId parameters requestBody responses deprecated servers security")

var parameterKeys = keys("$ref name in description required deprecated schema content")

var bodyKeys = keys("$ref content required")

var responseKeys = keys("$ref content summary")

var mediaKeys = keys("schema")

var schemaKeys = keys("$ref type properties required items enum const allOf oneOf anyOf additionalProperties" +
	" format nullable title description readOnly writeOnly deprecated default discriminator" +
	" minimum maximum exclusiveMinimum exclusiveMaximum minLength maxLength minItems maxItems minProperties maxProperties" +
	" contentEncoding contentMediaType prefixItems $defs definitions $schema $id $anchor $comment")

// shaping lists the keywords that say what a schema holds, besides type. The
// others say something about a value that is already known.
var shaping = keys("properties required items enum const oneOf anyOf additionalProperties format" +
	" minimum maximum exclusiveMinimum exclusiveMaximum minLength maxLength minItems maxItems minProperties maxProperties" +
	" contentEncoding contentMediaType prefixItems")

// verbs lists the keys of a path that are operations.
var verbs = keys("get put post delete options head patch trace")

// keys returns the words of list as a set.
func keys(list string) map[string]bool {
	out := map[string]bool{}
	for _, k := range strings.Fields(list) {
		out[k] = true
	}
	return out
}
