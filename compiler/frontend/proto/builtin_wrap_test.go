package proto

import (
	"testing"

	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TestByDescriptorOfAnotherFile requires that a descriptor of another file has
// no location, and that one of the owning file keeps its location.
func TestByDescriptorOfAnotherFile(t *testing.T) {
	own := durationpb.File_google_protobuf_duration_proto
	info := &descriptorpb.SourceCodeInfo{Location: []*descriptorpb.SourceCodeInfo_Location{
		{Path: []int32{4, 0}, Span: []int32{1, 0, 2, 1}, LeadingComments: ptr(" Duration.\n")},
	}}
	l := newLocations(own, info)
	if got := l.ByDescriptor(own.Messages().Get(0)).LeadingComments; got != " Duration.\n" {
		t.Errorf("the owning file's message has comments %q, want its own", got)
	}
	other := timestamppb.File_google_protobuf_timestamp_proto.Messages().Get(0)
	if got := l.ByDescriptor(other); got.LeadingComments != "" || got.EndLine != 0 {
		t.Errorf("a message of another file has location %+v, want none", got)
	}
}

// ptr returns a pointer to s.
func ptr(s string) *string { return &s }
