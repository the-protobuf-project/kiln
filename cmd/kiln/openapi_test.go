package main

import (
	"os"
	"strings"
	"testing"
)

// petstore is a small OpenAPI document.
const petstore = `openapi: 3.0.3
info: {title: Pet Store, version: 1.0.0}
paths:
  /pets/{id}:
    get:
      operationId: getPet
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses:
        '200':
          description: ok
          content: {application/json: {schema: {$ref: '#/components/schemas/Pet'}}}
components:
  schemas:
    Pet:
      type: object
      properties:
        name: {type: string}
        tag: {type: string}
`

func TestOpenAPI(t *testing.T) {
	git, _ := repo(t)
	if err := os.WriteFile("api.yaml", []byte(petstore), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "api.yaml")
	git("commit", "-q", "-m", "api")
	code, out, errs := kiln("--emit=ir", "api.yaml")
	if code != 0 || !strings.Contains(out, "  message pet_store.v1.Pet\n") || !strings.Contains(out, "      http GET /pets/{id}\n") {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	fakePlugin(t, "exit 0") // so that a plugin is found and it is the input that is wrong
	for _, args := range [][]string{{"--emit=descriptors"}, {"--emit=fake=gen"}, {"--fix"}} {
		code, _, errs := kiln(append(args, "api.yaml")...)
		if code != 2 || !strings.Contains(errs, "protos") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errs)
		}
	}
	if code, _, errs := kiln("api.yaml", "protos"); code != 1 || !strings.Contains(errs, "kiln::input::mixed") {
		t.Errorf("mixed: exit %d, stderr %q", code, errs)
	}
	change(t, "api.yaml", "        name: {type: string}\n", "        weight: {type: number}\n        name: {type: string}\n")
	if code, _, errs := kiln("--against=HEAD", "api.yaml"); code != 0 {
		t.Errorf("a property added: exit %d, stderr:\n%s", code, errs)
	}
	change(t, "api.yaml", "        tag: {type: string}\n", "")
	code, _, errs = kiln("--against=HEAD", "api.yaml")
	if code != 1 || !strings.Contains(errs, "error[kiln::breaking::removed]: field tag of Pet was removed") || !strings.Contains(errs, "HEAD:api.yaml") {
		t.Errorf("a property removed: exit %d, stderr:\n%s", code, errs)
	}
}
