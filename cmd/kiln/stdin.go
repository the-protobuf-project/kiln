package main

import (
	"fmt"
	"io"

	"github.com/the-protobuf-project/kiln/compiler/frontend/descset"
)

// readStdin returns the inputs to give the driver instead of reading them:
// stdin, when paths has "-", which is an encoded FileDescriptorSet. Plugins
// send their request's files that way, with no files to write. It returns
// nil when no path is "-".
func readStdin(stdin io.Reader, paths []string) (map[string][]byte, error) {
	switch n := countStdin(paths); {
	case n == 0:
		return nil, nil
	case n > 1:
		return nil, fmt.Errorf("stdin can be read once: give - once")
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return nil, fmt.Errorf("reading stdin: %w", err)
	}
	return map[string][]byte{descset.Stdin: data}, nil
}

// countStdin returns how many of paths are "-".
func countStdin(paths []string) int {
	n := 0
	for _, p := range paths {
		if p == descset.Stdin {
			n++
		}
	}
	return n
}
