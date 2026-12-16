package aip

import (
	"encoding/json"
	"testing"
)

func TestJSON(t *testing.T) {
	for want, v := range map[string]any{
		`["create_time","expire_time"]`: CreateTime | ExpireTime,
		`[]`:                            Times(0),
		`{"max":0}`:                     Count{Bounded: true},
		`{"max":10,"min":2}`:            Count{Min: 2, Max: 10, Bounded: true},
	} {
		if got, err := json.Marshal(v); err != nil || string(got) != want {
			t.Errorf("%#v is %s, %v, want %s", v, got, err, want)
		}
	}
}
