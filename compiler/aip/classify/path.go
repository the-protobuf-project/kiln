package classify

import (
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/aip/pattern"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// ofPath returns a Result for the resource whose name the HTTP path of the
// method binds to the field f: for "/v1/{name=shelves/*/books/*}:archive"
// and the field "name", the resource with the pattern
// "shelves/{shelf}/books/{book}". It is how a custom method whose name field
// has no resource_reference still has a resource. It returns the zero Result
// when the method has no such path, when no resource of the module has the
// pattern, and when resources of two types have it. f may be nil.
func (s *shape) ofPath(f *ir.Field) Result {
	if f == nil {
		return Result{}
	}
	var found []ir.Ref
	for _, h := range s.method.HTTP {
		bound, ok := binding(h.Path, f.Short())
		if !ok {
			continue
		}
		for i := range s.m.Resources {
			res := &s.m.Resources[i]
			if !has(res, bound) {
				continue
			}
			if len(found) > 0 && s.m.Resources[found[0].Index].Name != res.Name {
				return Result{}
			}
			found = append(found, ir.Ref{Kind: ir.KindResource, Index: uint32(i)})
		}
		if len(found) > 0 {
			break
		}
	}
	r := s.m.Nearest(found, s.pkg)
	if r.IsZero() {
		return Result{}
	}
	return Result{Message: s.m.Resources[r.Index].Message, Resource: r}
}

// ofChildren returns a Result for the resource whose collection the method
// acts on: the one the child_type of the request's parent field names, as
// for "ImportBooks" on "/v1/{parent=shelves/*}/books:import". It returns
// the zero Result when the request has no such field, and when the resource
// is not in the module.
func (s *shape) ofChildren() Result {
	f := s.find(s.in, func(f *ir.Field) bool {
		return f.Short() == "parent" && f.Type.Scalar == ir.String && single(f) && f.Reference.ChildType != ""
	})
	if f == nil {
		return Result{}
	}
	r, ok := s.m.ResourceFrom(f.Reference.ChildType, s.pkg)
	if !ok {
		return Result{}
	}
	return Result{Message: s.m.Resources[r.Index].Message, Resource: r}
}

// binding returns what the path template binds to the field called name, as
// a resource pattern: "shelves/{0}/books/{1}" for "shelves/*/books/*". It
// returns false when the template does not bind the field, and when it binds
// it to "*" or to a "**", which say nothing about the resource.
func binding(path, name string) (pattern.Pattern, bool) {
	t, err := pattern.ParseTemplate(path)
	if err != nil {
		return pattern.Pattern{}, false
	}
	for _, v := range t.Variables {
		if v.FieldPath != name || v.Pattern == "*" {
			continue
		}
		parts := strings.Split(v.Pattern, "/")
		for i, part := range parts {
			switch part {
			case "**":
				return pattern.Pattern{}, false
			case "*":
				parts[i] = "{v" + strconv.Itoa(i) + "}"
			}
		}
		p, err := pattern.Parse(strings.Join(parts, "/"))
		return p, err == nil
	}
	return pattern.Pattern{}, false
}

// has reports whether one of the patterns of res names the place bound does.
func has(res *ir.Resource, bound pattern.Pattern) bool {
	for _, text := range res.Patterns {
		if p, err := pattern.Parse(text); err == nil && p.Matches(bound) {
			return true
		}
	}
	return false
}
