package wind

import (
	"encoding/json"
	"testing"
)

func TestStrongest(t *testing.T) {
	for payload, want := range map[string]float64{
		`{"wind":12.4,"gust":69.2}`: 69.2, // gust between two messages
		`{"wind":60}`:               60,   // station without gust
		`{"wind":60,"gust":0}`:      60,
		`{"wind":0,"gust":0}`:       0,
	} {
		var m MessageType
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			t.Fatal(err)
		}
		if got := m.strongest(); got != want {
			t.Errorf("%s: got %v, want %v", payload, got, want)
		}
	}
}
