package main

import (
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/fact/export"
	irexport "github.com/the-protobuf-project/kiln/compiler/ir/export"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// emitters maps each built-in --emit kind to the function that produces it.
// Any other kind names a protoc plugin.
//
// "descriptors" is level 0, an encoded FileDescriptorSet. "ir" is the
// canonical text form of level 1. "facts" is every fact as JSON, in the
// versioned format of docs/facts.md. "ir-json" is the IR as JSON, in the
// versioned format of docs/ir.md. "plugin-context" is what kiln attaches to
// the request of a plugin, an encoded kiln.plugin.v1.Context of every file;
// "plugin-request" is the whole request, with the Context attached and every
// input as a file to generate, for a plugin's tests. See docs/plugins.md.
var emitters = map[string]func(res *driver.Result, deps bool) ([]byte, error){
	"descriptors": func(res *driver.Result, _ bool) ([]byte, error) {
		return protoc.DescriptorSet(res.Descriptors)
	},
	"ir": func(res *driver.Result, deps bool) ([]byte, error) {
		if deps {
			return []byte(text.Print(res.Module)), nil
		}
		return []byte(text.PrintFiles(res.Module, res.Roots)), nil
	},
	"facts": func(res *driver.Result, deps bool) ([]byte, error) {
		if deps {
			return export.JSON(res.Facts, nil)
		}
		return export.JSON(res.Facts, res.Roots)
	},
	"plugin-context": func(res *driver.Result, _ bool) ([]byte, error) {
		c, err := protoc.NewContext(version, res.Facts)
		if err != nil {
			return nil, err
		}
		return proto.MarshalOptions{Deterministic: true}.Marshal(c)
	},
	"plugin-request": func(res *driver.Result, _ bool) ([]byte, error) {
		c, err := protoc.NewContext(version, res.Facts)
		if err != nil {
			return nil, err
		}
		req, err := protoc.Request(res.Descriptors, "")
		if err != nil {
			return nil, err
		}
		return protoc.Encode(req, c)
	},
	"ir-json": func(res *driver.Result, deps bool) ([]byte, error) {
		if deps {
			return irexport.JSON(res.Module, nil)
		}
		return irexport.JSON(res.Module, res.Roots)
	},
}

// emitKinds returns the built-in --emit kinds, sorted.
func emitKinds() []string {
	var out []string
	for kind := range emitters {
		out = append(out, kind)
	}
	sort.Strings(out)
	return out
}

// needDescriptors returns an error when the flags ask for something that only
// protos can give: level 0, which plugins read, or edits of the files.
func needDescriptors(paths []string, outputs []output, fix bool) error {
	if fix && !driver.HasSource(paths) {
		return fmt.Errorf("--fix edits the text of protos, and a descriptor set has none; fix the protos it was made from")
	}
	if driver.HasDescriptors(paths) {
		return nil
	}
	if fix {
		return fmt.Errorf("--fix edits protos, and kiln has no fixes for an OpenAPI document or a GraphQL schema")
	}
	for _, o := range outputs {
		if o.gen != nil || o.kind == "descriptors" || o.kind == "plugin-request" {
			return fmt.Errorf("--emit=%s needs protobuf descriptors, which only protos and descriptor sets have; facts, ir and ir-json can be written from any input", o.kind)
		}
	}
	return nil
}

// output is one --emit. For a built-in kind, path is the file to write or
// "" for stdout. For a protoc plugin, gen is the plugin and path the
// directory to write into.
type output struct {
	kind string
	path string
	gen  *protoc.Generator
}

// parseEmits reads the --emit values, each KIND, KIND=FILE or PLUGIN=DIR,
// and the -C values, each PLUGIN.KEY or PLUGIN.KEY=VALUE.
func parseEmits(values, codegen []string) ([]output, error) {
	params := map[string][]string{}
	for _, v := range codegen {
		name, param, ok := strings.Cut(v, ".")
		if !ok || name == "" || param == "" {
			return nil, fmt.Errorf("-C takes PLUGIN.KEY=VALUE, such as go.paths=source_relative, not %q", v)
		}
		params[name] = append(params[name], param)
	}
	var out []output
	for _, v := range values {
		kind, path, hasPath := strings.Cut(v, "=")
		if hasPath && path == "" {
			return nil, fmt.Errorf("--emit=%s= says no place to write", kind)
		}
		o := output{kind: kind, path: path}
		if emitters[kind] == nil {
			gen, err := protoc.Find(kind)
			if err != nil {
				return nil, fmt.Errorf("--emit does not know %q: it is not one of %s, and there is %w", kind, strings.Join(emitKinds(), ", "), err)
			}
			if !hasPath {
				return nil, fmt.Errorf("--emit=%s needs a directory, as --emit=%s=gen", kind, kind)
			}
			gen.Param = strings.Join(params[kind], ",")
			delete(params, kind)
			o.gen = &gen
		}
		out = append(out, o)
	}
	for name := range params {
		return nil, fmt.Errorf("-C %s.%s is for a plugin that --emit does not name", name, params[name][0])
	}
	return out, nil
}
