package diag

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

func TestCollectorSorts(t *testing.T) {
	var c Collector
	at := func(line int) source.Span {
		return source.Span{File: "a.proto", Start: source.Pos{Line: line, Col: 1}}
	}
	c.Report(New("b", Warning, at(5), "late"))
	c.Report(New("a", Error, at(1), "early").WithHelp("fix %s", "it"))
	all := c.All()
	if all[0].Code != "a" || all[0].Help != "fix it" {
		t.Fatalf("got %+v", all[0])
	}
	if !c.HasErrors() || c.Count(Warning) != 1 {
		t.Fatal("bad counts")
	}
	if got := all[0].Error(); got != "a.proto:1:1: error[a]: early" {
		t.Fatalf("Error() = %q", got)
	}
}
