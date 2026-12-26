package attractor

import (
	"slices"
	"testing"
)

// A figure that is fitted to its picture is fitted once, whatever its knobs are
// turned to and whatever it hears, but for those that make it another figure.
func TestTheFiguresAreFittedOnce(t *testing.T) {
	another := []string{"billiard-table", "padic-prime", "padic-dim", "unitdist-set", "unitdist-dim", "bands-dim"}
	checked := 0
	for _, key := range SoundFigures {
		figure := NewSoundFigure(key)
		fitted, ok := figure.(FittedFigure)
		if !ok {
			continue
		}
		checked++
		figure.FigureNext(0.02)
		for _, k := range ModelOf(key).Knobs {
			if slices.Contains(another, k.ID) {
				continue
			}
			for _, share := range []float32{0, 0.3, 0.7, 1} {
				figure.Set(k.ID, k.Min+share*(k.Max-k.Min))
				figure.FigureNext(0.02)
			}
			figure.Set(k.ID, k.Def)
		}
		KeysPressed(figure, []int{60, 64, 67}, []int{60, 64, 67})
		for range 40 {
			figure.FigureNext(0.05)
		}
		KeysPressed(figure, nil, nil)
		for range 80 {
			figure.FigureNext(0.05)
		}
		if n := fitted.FitTimes(); n != 1 {
			t.Errorf("%s was fitted %d times", key, n)
		}
		fitted.Refit()
		figure.FigureNext(0.02)
		if n := fitted.FitTimes(); n != 2 {
			t.Errorf("%s was fitted %d times, want 2 after its view is reset", key, n)
		}
	}
	if checked < 9 {
		t.Errorf("%d figures checked", checked)
	}
}
