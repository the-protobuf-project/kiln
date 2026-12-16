package ir

import "slices"

// files checks the references each file holds.
func (v *verifier) files() {
	for i := range v.m.Files {
		f := &v.m.Files[i]
		if f.File != FileID(i) {
			v.report(&f.Node, CodeBadRef, "file %q is at index %d but says it is file %d", f.Name, i, f.File)
		}
		for _, imp := range f.Imports {
			v.ref(&f.Node, Ref{Kind: KindFile, Index: uint32(imp)}, KindFile, false, "import")
		}
		for _, imp := range f.OptionImports {
			v.ref(&f.Node, Ref{Kind: KindFile, Index: uint32(imp)}, KindFile, false, "option import")
		}
		v.indexes(&f.Node, f.Messages, KindMessage, "message")
		v.indexes(&f.Node, f.Enums, KindEnum, "enum")
		v.indexes(&f.Node, f.Services, KindService, "service")
		for _, imp := range f.Public {
			if !slices.Contains(f.Imports, imp) {
				v.report(&f.Node, CodeBadRef, "file %q has a public import, file %d, that is not one of its imports", f.Name, imp)
			}
		}
		v.indexes(&f.Node, f.Resources, KindResource, "resource")
		v.indexes(&f.Node, f.Extensions, KindExtension, "extension")
	}
}

// messages checks each message's parent, children and resource.
func (v *verifier) messages() {
	for i := range v.m.Messages {
		msg := &v.m.Messages[i]
		n := &msg.Node
		v.ref(n, msg.Parent, KindMessage, true, "parent")
		v.ref(n, msg.Resource, KindResource, true, "resource")
		v.indexes(n, msg.Nested, KindMessage, "nested message")
		v.indexes(n, msg.Enums, KindEnum, "nested enum")
		v.indexes(n, msg.Extensions, KindExtension, "nested extension")
		if !v.children(n, msg.Fields, KindField, "fields") {
			continue
		}
		for j := range int(msg.Fields.Len) {
			if f := &v.m.Fields[msg.Fields.At(j)]; f.Parent != uint32(i) {
				v.report(&f.Node, CodeBadRef, "field %q is listed by message %d but names message %d as its parent", f.Name, i, f.Parent)
			}
		}
	}
}

// fields checks each field's parent, type and oneof.
func (v *verifier) fields() {
	for i := range v.m.Fields {
		f := &v.m.Fields[i]
		n := &f.Node
		parent := Ref{Kind: KindMessage, Index: f.Parent}
		v.ref(n, parent, KindMessage, false, "parent")
		if v.m.Has(parent) && int(f.Oneof) > len(v.m.Messages[f.Parent].Oneofs) {
			v.report(n, CodeBadRef, "field %q is in oneof %d, but its message has %d", f.Name, f.Oneof, len(v.m.Messages[f.Parent].Oneofs))
		}
		v.fieldType(f)
	}
}

// fieldType checks the type of a field or an extension.
func (v *verifier) fieldType(f *Field) {
	n := &f.Node
	switch f.Type.Scalar {
	case ScalarInvalid:
		v.report(n, CodeBadRef, "field %q has no type", f.Name)
	case MessageType:
		v.ref(n, f.Type.Ref, KindMessage, false, "type")
	case EnumType:
		v.ref(n, f.Type.Ref, KindEnum, false, "type")
	default:
		if !f.Type.Ref.IsZero() {
			v.report(n, CodeBadRef, "field %q is a %s but also points at a %s", f.Name, f.Type.Scalar, f.Type.Ref.Kind)
		}
	}
	if (f.Card == Map) != (f.MapKey != ScalarInvalid) {
		v.report(n, CodeBadRef, "field %q: a map key type is set exactly when the field is a map", f.Name)
	}
}

// extensions checks the message each extension extends, its scope and type.
func (v *verifier) extensions() {
	for i := range v.m.Extensions {
		x := &v.m.Extensions[i]
		v.ref(&x.Node, Ref{Kind: KindMessage, Index: x.Parent}, KindMessage, false, "extended message")
		v.ref(&x.Node, x.Scope, KindMessage, true, "scope")
		v.fieldType(&x.Field)
	}
}

// enums checks each enum's parent and values.
func (v *verifier) enums() {
	for i := range v.m.Enums {
		e := &v.m.Enums[i]
		v.ref(&e.Node, e.Parent, KindMessage, true, "parent")
		if !v.children(&e.Node, e.Values, KindEnumValue, "values") {
			continue
		}
		for j := range int(e.Values.Len) {
			if val := &v.m.EnumValues[e.Values.At(j)]; val.Parent != uint32(i) {
				v.report(&val.Node, CodeBadRef, "value %q is listed by enum %d but names enum %d as its parent", val.Name, i, val.Parent)
			}
		}
	}
}

// services checks each service's methods and their request and response.
func (v *verifier) services() {
	for i := range v.m.Services {
		s := &v.m.Services[i]
		if !v.children(&s.Node, s.Methods, KindMethod, "methods") {
			continue
		}
		for j := range int(s.Methods.Len) {
			if m := &v.m.Methods[s.Methods.At(j)]; m.Parent != uint32(i) {
				v.report(&m.Node, CodeBadRef, "method %q is listed by service %d but names service %d as its parent", m.Name, i, m.Parent)
			}
		}
	}
	for i := range v.m.Methods {
		m := &v.m.Methods[i]
		v.ref(&m.Node, Ref{Kind: KindService, Index: m.Parent}, KindService, false, "parent")
		v.ref(&m.Node, m.Input, KindMessage, false, "request")
		v.ref(&m.Node, m.Output, KindMessage, false, "response")
	}
}

// resources checks the message each resource points back at.
func (v *verifier) resources() {
	for i := range v.m.Resources {
		r := &v.m.Resources[i]
		v.ref(&r.Node, r.Message, KindMessage, true, "message")
	}
}
