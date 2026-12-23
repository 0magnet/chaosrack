package beampath

import (
	"math"
	"testing"
)

// Names keep apart from each other whichever way the figure is turned.
func TestLabelsKeepApart(t *testing.T) {
	var path Path
	var l Labels
	for step := range 90 {
		sin, cos := math.Sincos(float64(step) * math.Pi / 45)
		view := View{Across: Point{cos, 0, sin}, Up: Point{0, 1}, Toward: Point{-sin, 0, cos}}
		var labels []Label
		for i, text := range []string{"0", "64", "32", "16", "8", "4", "2", "1"} {
			s, c := math.Sincos(float64(i) * 0.4)
			labels = append(labels, Label{Text: text, At: Point{c, 0.2 * float64(i%3), s}, Room: 0.05, High: 0.24, Light: 2, Must: true})
		}
		path.Reset()
		l.Write(&path, view, labels, 3)
		if len(l.written) != len(labels) {
			t.Fatalf("step %d: %d of %d names written", step, len(l.written), len(labels))
		}
		for i, a := range l.written {
			for _, b := range l.written[:i] {
				if a.over(b, 0) {
					t.Fatalf("step %d: one name is over another", step)
				}
			}
		}
	}
}
