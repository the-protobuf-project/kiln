package openapi

import (
	"strings"
	"testing"
)

func TestPackageOf(t *testing.T) {
	for _, tc := range []struct{ title, version, want string }{
		{"Pet Store", "1.4.2", "pet_store.v1"},
		{"Pet Store", "2.0.0-beta.1", "pet_store.v2beta1"},
		{"Pet Store", "v3alpha", "pet_store.v3alpha"},
		{"Pet Store", "2024-06-20", "pet_store.v20240620"},
		{"Pet Store", "latest", "pet_store"},
		{"Pet Store", "", "pet_store"},
		{"HTTPServer API", "1", "http_server_api.v1"},
		{"100% API", "1", "_100_api.v1"},
		{"???", "1", "api.v1"},
	} {
		if got := packageOf(tc.title, tc.version, "dir/api.yaml"); got != tc.want {
			t.Errorf("packageOf(%q, %q) = %q, want %q", tc.title, tc.version, got, tc.want)
		}
	}
}

func TestNames(t *testing.T) {
	for in, want := range map[string]string{
		"createTime": "create_time", "userIDs": "user_ids", "HTTPServer": "http_server",
		"X-Request-Id": "x_request_id", "-name": "minus_name", "2fa": "_2fa", "": "empty",
	} {
		if got := snake(in); got != want {
			t.Errorf("snake(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"pet store": "PetStore", "listPets": "ListPets", "my-API": "MyAPI"} {
		if got := camel(in); got != want {
			t.Errorf("camel(%q) = %q, want %q", in, got, want)
		}
	}
	if got := valueName("Status", "in-progress"); got != "STATUS_IN_PROGRESS" {
		t.Errorf("valueName = %q", got)
	}
}

// TestNumbersKeep checks that the number of a field depends on its name and
// not on what else the message has, or in which order.
func TestNumbersKeep(t *testing.T) {
	doc := func(props ...string) map[string]int32 {
		text := "openapi: 3.0.0\ninfo: {title: T, version: '1'}\npaths: {}\ncomponents:\n  schemas:\n    A:\n      properties:\n"
		for _, p := range props {
			text += "        " + p + ": {type: string}\n"
		}
		res, diags, err := compileText(t, "api.yaml", text)
		if err != nil {
			t.Fatal(err, diags)
		}
		out := map[string]int32{}
		for _, f := range res.Module.Fields {
			if strings.HasPrefix(f.Name, "t.v1.A.") {
				out[f.Short()] = f.Number
			}
		}
		return out
	}
	first := doc("name", "size", "color")
	later := doc("weight", "color", "name", "aaa", "size")
	for name, n := range first {
		if later[name] != n {
			t.Errorf("%s was %d and is %d", name, n, later[name])
		}
		if n < 1 || n > lastNumber || n >= 19000 && n <= 19999 {
			t.Errorf("%s has the number %d, which protobuf does not allow", name, n)
		}
	}
	taken := map[int32]bool{}
	a := numberOf("a", taken)
	if b := numberOf("a", taken); b == a {
		t.Error("a number that is taken was given again")
	}
}
