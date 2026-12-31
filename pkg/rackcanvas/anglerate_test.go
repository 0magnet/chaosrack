package rackcanvas

import (
	"math"
	"strconv"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

// A mouse turns the angles of the model inside round and round as the page's, in the bank
// and in their own module, and their speed by the cap, the small knob and the lower display.
func TestAMouseTurnsTheAnglesOfTheModelInsideAndTheirSpeeds(t *testing.T) {
	b := fingerBenchNew(t)
	set := func(id, v string) {
		i, ok := b.c.surf.Index(id)
		if !ok {
			t.Fatalf("no control %s", id)
		}
		b.c.set(i, v)
	}
	value := func(id string) float64 {
		i, ok := b.c.surf.Index(id)
		if !ok {
			t.Fatalf("no control %s", id)
		}
		v, err := strconv.ParseFloat(b.c.surf.Controls[i].Value, 64)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	set("video-band", "MODEL")
	set(modelSelector, "ruttetra")
	b.draw()
	for _, face := range []string{"@bank", ""} {
		const angle, rate = "inside-x", "inside-rate-x"
		set(angle, "0")
		set(rate, "0")
		b.draw()
		place := b.c.probePlace(angle + face)
		if place.Err != "" {
			t.Fatal(place.Err)
		}
		b.draw()
		i, _ := b.c.surf.Index(angle + face)
		box := b.c.surf.Picture.Ctls[angle+face]
		knob, r := [2]float64{}, 0.0
		small := [2]float64{}
		for _, it := range b.c.surf.Picture.Items {
			if it == nil || !itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
				continue
			}
			at := b.c.pageToDevice(it.X, it.Y, it.W, it.H)
			switch {
			case it.Mark == "stepknob":
				small = middleOf(at)
			case it.Mark == "fine":
				knob = middleOf(at)
			case it.W > 60 && it.W == it.H:
				r = it.W / 2 * b.c.scale
			}
		}
		if r == 0 || knob == [2]float64{} || small == [2]float64{} {
			t.Fatalf("%s%s has its knob at %v, %v wide, and its small one at %v", angle, face, knob, r, small)
		}
		turn := func(at, deg float64) {
			b.mouse(glterm.Press, knob[0]+at, knob[1])
			for a := 0.0; a <= deg; a += 3 {
				s, c := math.Sincos(a * math.Pi / 180)
				b.mouse(glterm.Move, knob[0]+r*c, knob[1]+r*s)
			}
			b.mouse(glterm.Release, knob[0], knob[1])
			b.draw()
		}
		notch := func(x, y float64, up bool) {
			w := glterm.MouseEvent{X: float32(x), Y: float32(y), Button: glterm.WheelDown, Action: glterm.Press}
			if up {
				w.Button = glterm.WheelUp
			}
			b.c.Pointer(w)
			b.draw()
		}
		turn(r-2, 450)
		if got := value(angle); math.Abs(got-90) > 2 {
			t.Errorf("%s%s after a turn and a quarter: %v (control %d)", angle, face, got, i)
		}
		was := value(angle)
		notch(knob[0]+r-2, knob[1], true)
		if got := value(angle); math.Abs(got-was-5) > 0.01 {
			t.Errorf("a notch on %s%s: %v to %v", angle, face, was, got)
		}
		notch(knob[0], knob[1], true)
		if got := value(rate); math.Abs(got-0.1) > 1e-6 {
			t.Errorf("a notch on the cap of %s%s: speed %v", angle, face, got)
		}
		notch(small[0], small[1], true)
		if got := value(rate); math.Abs(got-0.2) > 1e-6 {
			t.Errorf("a notch on the small knob of %s%s: speed %v", angle, face, got)
		}
		turn(0, 60)
		if got := value(rate); got <= 0.2 {
			t.Errorf("a drag on the cap of %s%s: speed %v", angle, face, got)
		}
		turn(r-2, 3)
		if got := value(rate); got != 0 {
			t.Errorf("a hand on %s%s leaves the speed %v", angle, face, got)
		}
	}
}
