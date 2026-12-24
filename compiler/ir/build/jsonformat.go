package build

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// jsonFormat returns features.json_format as it holds for a file, a message
// or an enum, in the words of the IR: what it says, or else the nearest
// message around it that says, or else its file, and last the default of the
// file's syntax, which is LEGACY_BEST_EFFORT for proto2 and proto3 and ALLOW
// for every edition so far.
func jsonFormat(d protoreflect.Descriptor) string {
	for at := d; at != nil; at = at.Parent() {
		var fs *descriptorpb.FeatureSet
		switch o := at.Options().(type) {
		case *descriptorpb.MessageOptions:
			fs = o.GetFeatures()
		case *descriptorpb.EnumOptions:
			fs = o.GetFeatures()
		case *descriptorpb.FileOptions:
			fs = o.GetFeatures()
		}
		switch fs.GetJsonFormat() {
		case descriptorpb.FeatureSet_ALLOW:
			return "allow"
		case descriptorpb.FeatureSet_LEGACY_BEST_EFFORT:
			return "legacy_best_effort"
		}
	}
	if d.ParentFile().Syntax() == protoreflect.Editions {
		return "allow"
	}
	return "legacy_best_effort"
}

// ownJSONFormat returns jsonFormat of a message or an enum when it is not
// what its file has, and "" when it is, so that the IR says it only where
// it differs.
func ownJSONFormat(d protoreflect.Descriptor) string {
	if own := jsonFormat(d); own != jsonFormat(d.ParentFile()) {
		return own
	}
	return ""
}
