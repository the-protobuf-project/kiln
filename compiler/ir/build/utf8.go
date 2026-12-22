package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// unverified reports whether fd holds strings that a parser does not check
// to be UTF-8: every string of proto2, and in an edition the ones under
// features.utf8_validation = NONE. A map counts when its keys or its values
// are strings; both follow the feature of the map field.
func unverified(fd protoreflect.FieldDescriptor) bool {
	text := fd.Kind() == protoreflect.StringKind
	if fd.IsMap() {
		text = fd.MapKey().Kind() == protoreflect.StringKind || fd.MapValue().Kind() == protoreflect.StringKind
	}
	return text && utf8Validation(fd) == descriptorpb.FeatureSet_NONE
}

// utf8Validation returns features.utf8_validation as it holds for fd: what
// the field says, or else its file, and last the default of the file's
// syntax. Only a field and a file can set it.
func utf8Validation(fd protoreflect.FieldDescriptor) descriptorpb.FeatureSet_Utf8Validation {
	field, _ := fd.Options().(*descriptorpb.FieldOptions)
	file, _ := fd.ParentFile().Options().(*descriptorpb.FileOptions)
	for _, fs := range []*descriptorpb.FeatureSet{field.GetFeatures(), file.GetFeatures()} {
		if v := fs.GetUtf8Validation(); v != descriptorpb.FeatureSet_UTF8_VALIDATION_UNKNOWN {
			return v
		}
	}
	if fd.ParentFile().Syntax() == protoreflect.Proto2 {
		return descriptorpb.FeatureSet_NONE
	}
	return descriptorpb.FeatureSet_VERIFY
}
