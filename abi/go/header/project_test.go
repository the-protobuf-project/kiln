package header

import (
	"strings"
	"testing"
)

// Each line of the header starts with the prefix, so a line break in the
// credit must not start a line without it.
func TestSetProjectJoinsLines(t *testing.T) {
	for _, credit := range []string{
		"repo — https://example.com\nrm -rf /",
		"repo — https://example.com\r\nsecond line",
		"repo — https://example.com\rsecond line",
	} {
		use(t, "protoc-gen-x", credit)
		out := Render("//", Info{PluginVersion: "v1"})
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "//") {
				t.Errorf("credit %q gave a line with no prefix: %q", credit, line)
			}
		}
	}
}

func TestSetProjectKeepsCredit(t *testing.T) {
	credit := "grpc-gateway-rs — https://github.com/the-protobuf-project/grpc-gateway-rs"
	use(t, "protoc-gen-http", credit)
	if !strings.HasSuffix(Render("//", Info{}), "\n// "+credit) {
		t.Error("an ordinary credit should be kept as it is")
	}
}
