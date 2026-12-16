package lower

import "testing"

func TestNames(t *testing.T) {
	for in, want := range map[string]string{
		"createTime": "create_time", "userIDs": "user_ids", "HTTPServer": "http_server",
		"X-Request-Id": "x_request_id", "-name": "minus_name", "2fa": "_2fa", "": "empty",
	} {
		if got := Snake(in); got != want {
			t.Errorf("Snake(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"pet store": "PetStore", "listPets": "ListPets", "my-API": "MyAPI"} {
		if got := Camel(in); got != want {
			t.Errorf("Camel(%q) = %q, want %q", in, got, want)
		}
	}
	if got := ValueName("Status", "in-progress"); got != "STATUS_IN_PROGRESS" {
		t.Errorf("valueName = %q", got)
	}
}

// TestNumber checks that a number is in the range protobuf allows, and that one
// that is taken is not given again.
func TestNumber(t *testing.T) {
	taken := map[int32]bool{}
	a := Number("a", taken)
	if b := Number("a", taken); b == a {
		t.Error("a number that is taken was given again")
	}
	for _, name := range []string{"name", "size", "color", "x"} {
		if n := Number(name, map[int32]bool{}); n < 1 || n > LastNumber || n >= 19000 && n <= 19999 {
			t.Errorf("%s has the number %d, which protobuf does not allow", name, n)
		}
	}
}
