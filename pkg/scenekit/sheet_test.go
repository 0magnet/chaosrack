package scenekit

import (
	"encoding/json"
	"testing"
)

func TestSheetReadsAndWritesCurvesByName(t *testing.T) {
	const in = `{"tracks":{"drive":[{"at":0,"v":0},{"at":2,"v":1,"curve":"step"},{"at":4,"v":0.5,"curve":"linear"},{"at":6,"v":0.2,"curve":"easeout"},{"at":8,"v":0.4,"curve":"exp"}]}}`
	var s Sheet
	if err := json.Unmarshal([]byte(in), &s); err != nil {
		t.Fatal(err)
	}
	if c := s.Tracks["drive"][1].Curve; c != CurveStep {
		t.Fatalf("curve %v, not step", c)
	}
	if v, ok := s.Value("drive", 3); !ok || v != 1 {
		t.Errorf("drive at 3 is %v %v, held at 1 by the step", v, ok)
	}
	if _, ok := s.Value("hats", 3); ok {
		t.Error("a control with no keys had a value")
	}
	b, err := json.Marshal(&s)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != in {
		t.Errorf("wrote %s", b)
	}
	if err := json.Unmarshal([]byte(`{"tracks":{"a":[{"at":0,"v":0,"curve":"wobble"}]}}`), &s); err == nil {
		t.Error("a curve with no such name was read")
	}
}
