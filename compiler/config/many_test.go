package config

import (
	"strings"
	"testing"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// TestAcceptDeleterMany checks that a long list, all of which is of no use
// once its breaks are released, does not cost a parse of the file per entry.
func TestAcceptDeleterMany(t *testing.T) {
	const count = 4000
	text := "against:\n  accept:\n" + strings.Repeat("    - break: removed\n      node: a.A\n      reason: r\n", count)
	start := time.Now()
	remove := AcceptDeleter(source.NewFile("kiln.yaml", []byte(text)))
	for i := range count {
		if _, ok := remove(i); !ok {
			t.Fatalf("entry %d has no fix", i)
		}
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("took %s", took)
	}
}
