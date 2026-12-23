package protoc

import (
	"bytes"
	"fmt"
)

// Insert puts content into target at the insertion point named point, as
// protoc does: above the line that holds "@@protoc_insertion_point(NAME)",
// each line of it after that line's indentation. So two insertions at one
// point stay in the order they were made. When "/*" and a space come right
// before the marker, the content goes before the comment and not above the
// line.
func Insert(target []byte, point string, content []byte) ([]byte, error) {
	at := bytes.Index(target, []byte("@@protoc_insertion_point("+point+")"))
	if at < 0 {
		return nil, fmt.Errorf("there is no insertion point %q", point)
	}
	if at > 3 && string(target[at-3:at-1]) == "/*" {
		at -= 3
	} else {
		at = bytes.LastIndexByte(target[:at], '\n') + 1
	}
	end := at
	for end < len(target) && (target[end] == ' ' || target[end] == '\t') {
		end++
	}
	indent := target[at:end]
	out := make([]byte, 0, len(target)+len(content))
	out = append(out, target[:at]...)
	if len(indent) == 0 {
		out = append(out, content...)
	} else {
		for _, line := range bytes.SplitAfter(content, []byte("\n")) {
			if len(line) > 0 {
				out = append(append(out, indent...), line...)
			}
		}
	}
	return append(out, target[at:]...), nil
}

// Merge puts each file of files that has an insertion point into the file
// of the same name before it, and returns the files that are left. It is
// for the output of one plugin; kiln does the same across the plugins of a
// run that write into one directory.
func Merge(files []File) ([]File, error) {
	var out []File
	at := map[string]int{}
	for _, f := range files {
		if f.InsertionPoint == "" {
			at[f.Name] = len(out)
			out = append(out, f)
			continue
		}
		i, ok := at[f.Name]
		if !ok {
			return nil, fmt.Errorf("inserts into %s, which it did not write before", f.Name)
		}
		merged, err := Insert(out[i].Content, f.InsertionPoint, f.Content)
		if err != nil {
			return nil, fmt.Errorf("inserts into %s, where %w", f.Name, err)
		}
		out[i].Content = merged
	}
	return out, nil
}
