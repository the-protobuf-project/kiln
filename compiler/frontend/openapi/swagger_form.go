package openapi

import "strings"

// sorted is the parameters of a list, told apart by where they are.
type sorted struct {
	kept  []*node // the ones that stay parameters
	body  *node   // the parameter in the body
	ref   *node   // a ref to one in the body, as the request body it becomes
	forms []*node // the ones of a form
}

// sort tells apart the parameters of a list. A $ref to a parameter of the
// document is looked at, since what it refers to says where it is.
func (s *swag) sort(list *node) sorted {
	var out sorted
	for _, one := range list.items() {
		if one.kind != object {
			out.kept = append(out.kept, one)
			continue
		}
		if ref, ok := one.find("$ref"); ok && ref.val.kind == text {
			name, local := strings.CutPrefix(ref.val.text, "#/parameters/")
			target := s.params.get(name)
			switch {
			case !local || target == nil:
				out.kept = append(out.kept, one)
			case target.str("in") == "body":
				to := word(ref.val.span, "#/components/requestBodies/"+name)
				out.ref = newObject(one.span, []member{{key: "$ref", at: ref.at, span: ref.span, val: to}})
			case target.str("in") == "formData":
				out.forms = append(out.forms, target)
			default:
				out.kept = append(out.kept, one)
			}
			continue
		}
		switch one.str("in") {
		case "body":
			out.body = one
		case "formData":
			out.forms = append(out.forms, one)
		default:
			out.kept = append(out.kept, s.param(one))
		}
	}
	return out
}

// request makes the request body of an operation from its parameters own and
// those of its path, shared. The one of the operation wins.
func (s *swag) request(own, shared sorted, consumes *node) (member, bool) {
	pick := own
	if own.body == nil && own.ref == nil && len(own.forms) == 0 {
		pick = shared
	}
	forms := own.forms
	for _, f := range shared.forms {
		if own.body == nil && own.ref == nil && !hasName(forms, f.str("name")) {
			forms = append(forms[:len(forms):len(forms)], f)
		}
	}
	switch {
	case pick.ref != nil:
		return member{key: "requestBody", at: pick.ref.span, span: pick.ref.span, val: pick.ref}, true
	case pick.body != nil:
		in, _ := pick.body.find("in")
		return member{key: "requestBody", at: in.val.span, span: pick.body.span, val: s.body(pick.body, consumes)}, true
	case len(forms) > 0:
		in, _ := forms[0].find("in")
		return member{key: "requestBody", at: in.val.span, span: forms[0].span, val: s.form(forms, consumes)}, true
	}
	return member{}, false
}

// hasName reports whether a parameter of list is called name.
func hasName(list []*node, name string) bool {
	for _, p := range list {
		if p.str("name") == name {
			return true
		}
	}
	return false
}

// form makes the request body of the form parameters, an object with a
// property for each. A form that sends a file is multipart.
func (s *swag) form(forms []*node, consumes *node) *node {
	var props []member
	var demands []*node
	file := false
	for _, p := range forms {
		name, _ := p.find("name")
		if name.val == nil {
			s.c.rep.Errorf(CodeInvalid, p.span, "a parameter needs a name")
			continue
		}
		var words []member
		for _, m := range p.keys {
			if schemaWords[m.key] || m.key == "description" {
				words = append(words, m)
			}
		}
		file = file || p.str("type") == "file"
		props = append(props, member{key: name.val.text, at: name.val.span, span: p.span, val: newObject(p.span, words)})
		if p.is("required") {
			demands = append(demands, word(name.val.span, name.val.text))
		}
	}
	in, _ := forms[0].find("in")
	kind := "application/x-www-form-urlencoded"
	if file {
		kind = "multipart/form-data"
	}
	var types []member
	for _, t := range s.types(consumes, s.consumes, in.val.span) {
		if strings.HasPrefix(t.key, "multipart/") || t.key == "application/x-www-form-urlencoded" {
			types = append(types, t)
		}
	}
	if len(types) == 0 {
		types = []member{{key: kind, at: in.val.span, span: in.val.span}}
	}
	at := member{key: "in", at: in.val.span, span: forms[0].span}
	obj := []member{entry("type", at, word(in.val.span, "object")), entry("properties", at, newObject(forms[0].span, props))}
	if len(demands) > 0 {
		obj = append(obj, entry("required", at, &node{kind: list, list: demands, span: forms[0].span}))
	}
	schema := newObject(forms[0].span, obj)
	return newObject(forms[0].span, []member{s.content(types, schema, at)})
}
