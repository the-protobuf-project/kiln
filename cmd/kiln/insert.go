package main

import (
	"fmt"
	"path/filepath"

	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// insertAll puts each artifact that has an insertion point into the file
// of the same path that an output before it made, as protoc does for the
// plugins of one run, and returns the files that are left. So a plugin that
// inserts, such as protoc-gen-tonic, comes after the one that writes the
// file, such as protoc-gen-prost, with the same output directory.
func insertAll(files []artifact) ([]artifact, error) {
	var out []artifact
	at := map[string]int{}
	for _, f := range files {
		path := filepath.Clean(f.path)
		if f.point == "" {
			if f.path != "" {
				at[path] = len(out)
			}
			out = append(out, f)
			continue
		}
		i, ok := at[path]
		if !ok {
			return nil, fmt.Errorf("protoc-gen-%s inserts into %s, which no plugin before it in this run wrote: "+
				"put the plugin that writes that file first, with the same output directory", f.by, f.path)
		}
		merged, err := protoc.Insert(out[i].data, f.point, f.data)
		if err != nil {
			return nil, fmt.Errorf("protoc-gen-%s inserts into %s, where %w", f.by, f.path, err)
		}
		out[i].data = merged
	}
	return out, nil
}
