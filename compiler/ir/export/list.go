package export

import (
	"bytes"
	"encoding/json"
)

// Span is where one part of a JSON text is: Length bytes from Offset.
type Span struct {
	Offset, Length int
}

// List writes {"version": version, member: items} as JSON, as json.Encoder
// does with SetIndent("", "  ") and SetEscapeHTML(false), and returns where
// each item is in it. Both formats are such a document, so a reader can
// decode one item alone, such as one file of the graph.
func List[T any](version, member string, items []T) ([]byte, []Span, error) {
	var out, one bytes.Buffer
	enc := json.NewEncoder(&one)
	enc.SetEscapeHTML(false)
	value := func(v any) ([]byte, error) {
		one.Reset()
		err := enc.Encode(v)
		return bytes.TrimSuffix(one.Bytes(), []byte("\n")), err
	}
	// value returns bytes of one, so each is written before the next.
	out.WriteString("{\n  \"version\": ")
	head, err := value(version)
	if err != nil {
		return nil, nil, err
	}
	out.Write(head)
	out.WriteString(",\n  ")
	name, _ := value(member)
	out.Write(name)
	out.WriteString(": [")
	enc.SetIndent("    ", "  ")
	spans := make([]Span, 0, len(items))
	for i := range items {
		data, err := value(items[i])
		if err != nil {
			return nil, nil, err
		}
		if i > 0 {
			out.WriteString(",")
		}
		out.WriteString("\n    ")
		spans = append(spans, Span{Offset: out.Len(), Length: len(data)})
		out.Write(data)
	}
	if len(items) > 0 {
		out.WriteString("\n  ")
	}
	out.WriteString("]\n}\n")
	return out.Bytes(), spans, nil
}
