package controlhand

import "testing"

func TestAWheelsClickIsANotch(t *testing.T) {
	var w WheelRoll
	for _, c := range []struct {
		down  float64
		click bool
		want  int
	}{{-120, false, 1}, {100, false, -1}, {-4, true, 1}, {53, true, -1}, {0, true, 0}, {0, false, 0}} {
		if got := w.Notches(c.down, 0, c.click); got != c.want {
			t.Errorf("%v pixels down, click %v: %d notches, want %d", c.down, c.click, got, c.want)
		}
	}
}

func TestATouchpadSlidesToANotch(t *testing.T) {
	var w WheelRoll
	at := 0.0
	slide := func(down float64, events int) (n int) {
		for range events {
			at += 16
			n += w.Notches(down, at, false)
		}
		return n
	}
	if n := slide(-6, 100); n != 6 {
		t.Errorf("600 pixels up came to %d notches, want 6", n)
	}
	at += 1000
	if n := slide(-90, 1); n != 0 {
		t.Errorf("90 pixels came to %d notches", n)
	}
	at += 1000
	if n := slide(-90, 1); n != 0 {
		t.Errorf("a slide after a rest went on from the one before: %d", n)
	}
	if n := slide(20, 5); n != -1 {
		t.Errorf("100 pixels back came to %d notches, want -1", n)
	}
}
