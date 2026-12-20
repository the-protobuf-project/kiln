package driver

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

// isIntrospection reports whether the file at path is a GraphQL introspection
// result: a JSON document whose top level has __schema, or has data that has
// it. Any other file, such as an OpenAPI document, is not, and so is a file
// that cannot be read. It reads the file only as far as it must.
func isIntrospection(path string) bool {
	if !strings.HasSuffix(strings.ToLower(path), ".json") || isDir(path) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	return hasSchema(json.NewDecoder(bufio.NewReader(f)))
}

// hasSchema reads the members of the top-level object of dec, and reports
// whether one is __schema, or is data that has __schema.
func hasSchema(dec *json.Decoder) bool {
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return false
	}
	for dec.More() {
		t, err := dec.Token()
		key, ok := t.(string)
		if err != nil || !ok {
			return false
		}
		switch key {
		case "__schema":
			return true
		case "openapi", "swagger":
			return false
		case "data":
			var data map[string]json.RawMessage
			if dec.Decode(&data) != nil {
				return false
			}
			if _, ok := data["__schema"]; ok {
				return true
			}
		default:
			var skip json.RawMessage
			if dec.Decode(&skip) != nil {
				return false
			}
		}
	}
	return false
}
