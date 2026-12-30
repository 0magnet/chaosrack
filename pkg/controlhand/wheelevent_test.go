package controlhand

import "testing"

func TestAWheelEventSaysHowFarAndWhetherItIsAClick(t *testing.T) {
	for _, c := range []struct {
		of    string
		e     WheelEvent
		down  float64
		click bool
	}{
		{"a mouse", WheelEvent{DeltaY: 100, TurnY: -120}, 100, true},
		{"a mouse, up", WheelEvent{DeltaY: -100, TurnY: 120}, -100, true},
		{"a mouse with Shift", WheelEvent{DeltaX: -100, TurnX: 120, Shift: true}, -100, true},
		{"sideways without Shift", WheelEvent{DeltaX: 100, TurnX: -120}, 0, false},
		{"a touchpad", WheelEvent{DeltaY: 7, TurnY: -21}, 7, false},
		{"Firefox's mouse", WheelEvent{DeltaY: 3, Unit: 1}, 3, true},
	} {
		if down, click := c.e.Moved(); down != c.down || click != c.click {
			t.Errorf("%s: %v, %v, want %v, %v", c.of, down, click, c.down, c.click)
		}
	}
}
