package export

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

const sourceText = `file pets.yaml
  syntax openapi
  edition 3.1
  message pets.Pet
    field id 1 string json=id
    field tag 2 string card=optional json=tag
    oneof kind
    field cat 3 .pets.Pet card=optional oneof=kind json=cat
    field dog 4 .pets.Pet card=optional oneof=kind json=dog
  message pets.ListPetsRequest
  message pets.Node
    field child 1 .pets.Node card=optional json=child
  service pets.Pets
    method ListPets
      input .pets.ListPetsRequest
      output .pets.Pet
    method Watch
      input .pets.ListPetsRequest
      output .pets.Pet
`

// sourceModule returns a module with every source-only member set.
func sourceModule(t *testing.T) *ir.Module {
	t.Helper()
	var c diag.Collector
	m := text.Parse("pets.kiln", []byte(sourceText), &c)
	if m == nil {
		t.Fatal(c.All())
	}
	span := source.Span{File: "pets.yaml", Start: source.Pos{Line: 3, Col: 5, Offset: 40}, End: source.Pos{Line: 3, Col: 20, Offset: 55}}
	pet, _ := m.Lookup("pets.Pet")
	p := &m.Messages[pet.Index]
	p.SourceName = "pet"
	p.SourceExtensions = []ir.SourceExtension{
		{Name: "x-immutable", Value: []byte("true"), Span: span},
		{Name: "x-owner", Value: []byte(`{"team":"pets","on_call":[1,2]}`)},
	}
	p.SourceKind, p.Implements = "object", []string{"pets.Node"}
	p.Oneofs[0].Discriminator = &ir.Discriminator{Property: "kind", Mapping: []ir.DiscriminatorMapping{{Value: "cat", Field: "cat"}, {Value: "dog", Field: "dog"}}}
	f := &m.Fields[p.Fields.Start+1]
	f.Location, f.Format, f.Nullable, f.ScalarName, f.SourceName = "query", "uuid", true, "pets.UUID", "Tag"
	f.Arguments = []ir.Field{
		{Node: ir.Node{Name: "pets.Pet.tag.limit", SourceName: "first"}, Number: 1, Type: ir.Type{Scalar: ir.Int32}, Card: ir.Optional, JSONName: "limit", Format: "int32"},
	}
	req, _ := m.Lookup("pets.ListPetsRequest")
	m.Messages[req.Index].Synthetic = true
	ref, _ := m.Lookup("pets.Pets.ListPets")
	mt := &m.Methods[ref.Index]
	mt.SourceName, mt.SourcePath, mt.Tags, mt.Summary, mt.Description = "listPets", "/pets/{id}", []string{"pets", "read"}, "List pets.", "All the pets."
	mt.Security = []ir.SecurityRequirement{
		{Schemes: []ir.SchemeUse{{Name: "oauth", Scopes: []string{"read:pets"}}, {Name: "key"}}},
		{},
	}
	mt.Upgrade = &ir.Upgrade{
		Protocol: "websocket", Description: "Switching.", Frame: "pets.Pet",
		Headers: []ir.ResponseHeader{
			{Name: "Upgrade", Description: "The protocol.", Required: true, Schema: []byte(`{"type":"string","enum":["websocket"]}`)},
			{Name: "X-Old", Deprecated: true},
		},
	}
	watch, _ := m.Lookup("pets.Pets.Watch")
	m.Methods[watch.Index].Upgrade = &ir.Upgrade{FrameSchema: []byte(`{"type":"object","properties":{"text":{"type":"string"}}}`)}
	file := &m.Files[0]
	file.Info = &ir.Info{
		Title: "Pets", Version: "1.2.0", Summary: "Pets.", Description: "The pet store.", TermsOfService: "https://pets.example/terms",
		Contact: &ir.Contact{Name: "Pets team", URL: "https://pets.example", Email: "pets@pets.example"},
		License: &ir.License{Name: "Apache 2.0", Identifier: "Apache-2.0", URL: "https://pets.example/license"},
	}
	file.Servers = []ir.Server{
		{URL: "https://{env}.pets.example/v1", Description: "Main.", Variables: []ir.ServerVariable{{Name: "env", Default: "api", Enum: []string{"api", "test"}, Description: "The stage."}}},
		{URL: "http://localhost:8080"},
	}
	file.SecuritySchemes = []ir.SecurityScheme{
		{Name: "key", Type: "apiKey", Description: "A key.", Location: "header", ParameterName: "X-Key"},
		{Name: "bearer", Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
		{Name: "oidc", Type: "openIdConnect", OpenIDConnectURL: "https://pets.example/.well-known/openid-configuration"},
		{Name: "oauth", Type: "oauth2", Flows: []ir.OAuthFlow{
			{Flow: "clientCredentials", TokenURL: "https://pets.example/token", RefreshURL: "https://pets.example/refresh", Scopes: []ir.Scope{{Name: "read:pets", Description: "Read."}, {Name: "write:pets"}}},
			{Flow: "authorizationCode", AuthorizationURL: "https://pets.example/auth", TokenURL: "https://pets.example/token"},
		}},
	}
	file.Scalars = []ir.CustomScalar{{Node: ir.Node{Name: "pets.UUID", File: file.File, Comment: "An identifier.", SourceName: "UUID"}, SpecifiedBy: "https://pets.example/uuid"}}
	return m
}

// TestSourceMembers writes a module that has every source-only member, checks
// the JSON against abi/testdata/formats/source.ir.json, which the tests of
// abi/go and abi/rust read, and looks at some of the members.
func TestSourceMembers(t *testing.T) {
	const path = "../../../abi/testdata/formats/source.ir.json"
	got, err := JSON(sourceModule(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	// abi/ is a Bazel module of its own, which a test of this one does not see.
	if os.Getenv("TEST_SRCDIR") == "" {
		want, err := os.ReadFile(path)
		if *update {
			err = os.WriteFile(path, got, 0o644)
			want = got
		}
		if err != nil || string(got) != string(want) {
			t.Errorf("%v, -update rewrites the file; got:\n%s", err, got)
		}
	}
	var doc irv1.Document
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatal(err)
	}
	f := doc.Files[0]
	pet, req := f.Messages[0], f.Messages[1]
	mt, watch := f.Services[0].Methods[0], f.Services[0].Methods[1]
	checks := map[string]bool{
		"info":                    f.Info.Contact.Email == "pets@pets.example" && f.Info.License.Identifier == "Apache-2.0",
		"servers":                 len(f.Servers) == 2 && f.Servers[0].Variables[0].Enum[1] == "test",
		"security schemes":        len(f.SecuritySchemes) == 4 && f.SecuritySchemes[3].Flows[0].Scopes[1].Name == "write:pets",
		"scalars":                 f.Scalars[0].SpecifiedBy != "" && f.Scalars[0].SourceName == "UUID",
		"source name":             pet.SourceName == "pet" && mt.SourceName == "listPets",
		"extensions":              compact(pet.SourceExtensions[1].Value) == `{"team":"pets","on_call":[1,2]}` && pet.SourceExtensions[0].Span != nil,
		"message":                 pet.SourceKind == "object" && pet.Implements[0] == "pets.Node" && req.Synthetic && !pet.Synthetic,
		"discriminator":           pet.Oneofs[0].Discriminator.Mapping[1].Field == "dog",
		"field":                   pet.Fields[1].Location == "query" && pet.Fields[1].Format == "uuid" && pet.Fields[1].Nullable && pet.Fields[1].ScalarName == "pets.UUID",
		"arguments":               len(pet.Fields[1].Arguments) == 1 && pet.Fields[1].Arguments[0].Format == "int32",
		"method":                  mt.SourcePath == "/pets/{id}" && len(mt.Tags) == 2 && mt.Summary == "List pets." && mt.Description == "All the pets.",
		"upgrade":                 mt.Upgrade.Protocol == "websocket" && mt.Upgrade.Frame == "pets.Pet" && len(mt.Upgrade.Headers) == 2 && mt.Upgrade.Headers[0].Required && mt.Upgrade.Headers[1].Deprecated && mt.Upgrade.Headers[1].Schema == nil,
		"upgrade schema":          watch.Upgrade.Frame == "" && compact(watch.Upgrade.FrameSchema) == `{"type":"object","properties":{"text":{"type":"string"}}}` && watch.Upgrade.Protocol == "",
		"security":                len(mt.Security) == 2 && mt.Security[0].Schemes[0].Scopes[0] == "read:pets" && len(mt.Security[1].Schemes) == 0,
		"empty alternative as {}": strings.Contains(string(got), "{},\n") || strings.Contains(string(got), "{}\n"),
	}
	for name, ok := range checks {
		if !ok {
			t.Errorf("%s is not as set", name)
		}
	}
}

// compact returns the JSON text v without white space: the writer indents a
// value with the rest, and a reader gets it as it was written.
func compact(v json.RawMessage) string {
	var b bytes.Buffer
	if err := json.Compact(&b, v); err != nil {
		return err.Error()
	}
	return b.String()
}
