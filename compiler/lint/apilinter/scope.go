package apilinter

import (
	"strings"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// outOfScope reports whether q is about a declaration that its rule cannot
// mean, so that no change to the API could make it pass. These are not rules
// switched off: the rule still runs on everything it is about.
//
//   - core::0192::has-comments on a proto2 group field. A group is one
//     declaration, and protoc keeps its comment on the group's message, which
//     the same rule checks. The field never has a comment of its own.
//   - core::0191::proto-version on a file that defines editions features. A
//     file that extends google.protobuf.FeatureSet cannot be proto3: protoc
//     refuses it. It holds codegen settings, not an API.
//   - core::0191::file-option-consistency on java_multiple_files when every
//     file of the package has the same value in effect. Edition 2024 removed
//     the option, so the rule reads it as false there, though it means true.
func outOfScope(q upstream.Problem) bool {
	switch q.RuleID {
	case "core::0192::has-comments":
		fd, ok := q.Descriptor.(protoreflect.FieldDescriptor)
		return ok && isGroup(fd)
	case "core::0191::proto-version":
		f, ok := q.Descriptor.(protoreflect.FileDescriptor)
		return ok && definesFeatures(f)
	case "core::0191::file-option-consistency":
		f, ok := q.Descriptor.(protoreflect.FileDescriptor)
		return ok && strings.Contains(q.Message, `"java_multiple_files"`) && javaFilesAgree(f)
	}
	return false
}

// isGroup reports whether fd is a proto2 group: a field and a message written
// as one declaration, "optional group Location = 1 { ... }".
func isGroup(fd protoreflect.FieldDescriptor) bool {
	md := fd.Message()
	if fd.Kind() != protoreflect.GroupKind || md == nil || fd.ParentFile().Syntax() != protoreflect.Proto2 {
		return false
	}
	if strings.ToLower(string(md.Name())) != string(fd.Name()) || md.ParentFile().Path() != fd.ParentFile().Path() {
		return false
	}
	if fd.IsExtension() {
		return md.Parent().FullName() == fd.Parent().FullName()
	}
	return md.Parent().FullName() == fd.ContainingMessage().FullName()
}

// definesFeatures reports whether f defines editions features: it extends
// google.protobuf.FeatureSet and has no services.
func definesFeatures(f protoreflect.FileDescriptor) bool {
	if f.Services().Len() > 0 {
		return false
	}
	exts := f.Extensions()
	for i := range exts.Len() {
		if exts.Get(i).ContainingMessage().FullName() == "google.protobuf.FeatureSet" {
			return true
		}
	}
	return false
}
