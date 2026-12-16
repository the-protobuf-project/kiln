package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/driver"
	"github.com/the-protobuf-project/kiln/ir/text"
)

// emitters maps each --emit kind to the function that produces it.
//
// "ir" is the canonical text form of the level 1 IR. "ir-json" is the whole
// module as JSON; its shape is provisional until the kiln.ir.v1 schema is
// published.
var emitters = map[string]func(w io.Writer, res *driver.Result, deps bool) error{
	"ir": func(w io.Writer, res *driver.Result, deps bool) error {
		dump := text.PrintFiles(res.Module, res.Roots)
		if deps {
			dump = text.Print(res.Module)
		}
		_, err := io.WriteString(w, dump)
		return err
	},
	"ir-json": func(w io.Writer, res *driver.Result, _ bool) error {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(res.Module)
	},
}

// emitKinds returns the known --emit kinds, sorted.
func emitKinds() []string {
	var out []string
	for kind := range emitters {
		out = append(out, kind)
	}
	sort.Strings(out)
	return out
}

// output is one --emit: a kind, and the file to write or "" for stdout.
type output struct {
	kind string
	path string
}

// parseEmits reads the --emit values, each KIND or KIND=FILE.
func parseEmits(values []string) ([]output, error) {
	var out []output
	for _, v := range values {
		kind, path, hasPath := strings.Cut(v, "=")
		if emitters[kind] == nil {
			return nil, fmt.Errorf("--emit does not know %q; it knows: %s", kind, strings.Join(emitKinds(), ", "))
		}
		if hasPath && path == "" {
			return nil, fmt.Errorf("--emit=%s= names no file", kind)
		}
		out = append(out, output{kind, path})
	}
	return out, nil
}

// write produces o. A file is written only once its content is complete.
func (o output) write(stdout io.Writer, res *driver.Result, deps bool) error {
	if o.path == "" {
		return emitters[o.kind](stdout, res, deps)
	}
	var buf bytes.Buffer
	if err := emitters[o.kind](&buf, res, deps); err != nil {
		return err
	}
	return os.WriteFile(o.path, buf.Bytes(), 0o644)
}
