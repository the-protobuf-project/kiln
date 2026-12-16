package patch

import (
	"strings"
	"testing"
)

func TestRename(t *testing.T) {
	files := map[string]string{
		"a.proto": head + `package a;
message Old {
  message Old2 {}
  Old self = 1; // Old stays in a comment
  map<string, Old> many = 2;
}
message Keep { string Old = 1; }
`,
		"b.proto": head + `package b;
import "a.proto";
message Use {
  repeated a.Old olds = 1;
  a.Old.Old2 other = 2;
  oneof one { .a.Old pick = 3; }
}
service S {
  rpc Get(a.Old) returns (stream a.Old);
}
`,
	}
	fs := compile(t, files)
	edits := Rename(fs, fs[0].Desc.Messages().Get(0), "New")
	want := strings.NewReplacer("message Old {", "message New {", "Old self", "New self", "string, Old>", "string, New>").Replace(files["a.proto"])
	if got := edited(fs[0], edits); got != want {
		t.Errorf("a.proto:\n%s", got)
	}
	// The path of a nested type names its parent, which Rename leaves: the
	// fixer sees that the result does not compile and takes it back.
	want = strings.NewReplacer("a.Old olds", "a.New olds", ".a.Old pick", ".a.New pick", "(a.Old)", "(a.New)", "stream a.Old", "stream a.New").Replace(files["b.proto"])
	if got := edited(fs[1], edits); got != want {
		t.Errorf("b.proto:\n%s", got)
	}
}
