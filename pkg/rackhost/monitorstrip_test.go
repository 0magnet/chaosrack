package rackhost

import (
	"image"
	"testing"
)

// Where the rack leaves a strip of the view, a monitor has the middle of it, where the
// model is, and else all of it.
func TestAMonitorShowsTheMiddleOfAStrip(t *testing.T) {
	var rec *recordScreen
	for _, test := range []struct {
		size image.Point
		want image.Rectangle
	}{
		{image.Pt(1100, 620), image.Rect(0, 0, 1100, 620)},
		{image.Pt(300, 100), image.Rect(0, 0, 300, 100)},
		{image.Pt(787, 21), image.Rect(379, 0, 407, 21)},
		{image.Pt(400, 0), image.Rect(0, 0, 400, 0)},
	} {
		if got := rec.part(test.size); got != test.want {
			t.Errorf("of %v it shows %v, want %v", test.size, got, test.want)
		}
	}
}
