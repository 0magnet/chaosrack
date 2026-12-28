package keysynth

import (
	"math"
	"testing"
)

// bodySources are the overtones as published, over the key's own pitch.
var bodySources = map[string][]float64{
	// Fletcher and Rossing, The Physics of Musical Instruments, section 2.15.
	BodyBar: {1, 2.756, 5.404, 8.933},
	// Squares of 9, 11 and 13, near 2:3:4 (https://en.wikipedia.org/wiki/Tubular_bell).
	BodyTube: {2, 2 * 121. / 81, 2 * 169. / 81},
	// https://en.wikipedia.org/wiki/Strike_tone, after Rossing.
	BodyBell: {0.5, 1, 1.183, 1.506, 2, 2.514, 2.662, 3.011, 4.166, 5.433, 6.796, 8.215},
	// https://www.acs.psu.edu/drussell/Demos/MembraneCircle/Circle.html
	BodyDrum: {1, 1.593, 2.135, 2.295, 2.653, 2.917},
	// Leissa, Vibration of Plates, NASA SP-160, page 10, to his four figures.
	BodyPlate: {1, 9.084 / 5.253, 12.23 / 5.253, 20.52 / 5.253, 21.6 / 5.253},
	// Rayleigh's drop: the root of l(l-1)(l+2).
	BodyBall: {1, math.Sqrt(30. / 8), 3, math.Sqrt(140. / 8)},
}

func TestBodiesHaveTheirPublishedOvertones(t *testing.T) {
	for body, want := range bodySources {
		modes := bodyModes[body]()
		for i, w := range want {
			if got := modes[i].ratio; math.Abs(got/w-1) > 0.006 {
				t.Errorf("%s: overtone %d is at %.4f, want %.4f", body, i+1, got, w)
			}
		}
		for i := 1; i < len(modes); i++ {
			if modes[i].ratio < modes[i-1].ratio {
				t.Errorf("%s: overtone %d lies under the one before", body, i+1)
			}
		}
	}
	if len(bodySources) != len(Bodies)-1 || len(bodyModes) != len(Bodies)-1 {
		t.Error("a body is not in the tables")
	}
}

// Where a body stands still a strike wakes only the floor of a mode, and where
// it moves most all of it.
func TestAStrikeWakesWhatMovesThere(t *testing.T) {
	for _, c := range []struct {
		body string
		mode int
		strk float64
		want float64
	}{
		{BodyBar, 1, 0, 1}, {BodyBar, 1, 0.2242, 0}, {BodyBar, 2, 0.5, 0}, {BodyBar, 2, 0.1321, 0},
		{BodyDrum, 1, 0.5, 1}, {BodyDrum, 2, 0.5, 0}, {BodyDrum, 4, 0.5, 1}, {BodyDrum, 1, 0, 0},
		{BodyPlate, 1, 0.5, 0}, {BodyPlate, 1, 0, 1}, {BodyPlate, 2, 0.5, 1},
		{BodyBall, 1, 0, 1}, {BodyBall, 2, 0.5, 0}, {BodyBell, 1, 0, 1}, {BodyBell, 1, 0.5, 0}, {BodyBell, 5, 0.5, 1},
	} {
		m := bodyModes[c.body]()[c.mode-1]
		if got := math.Abs(m.bent(c.strk)); math.Abs(got-c.want) > 0.003 {
			t.Errorf("%s: at %v overtone %d moves by %.4f, want %v", c.body, c.strk, c.mode, got, c.want)
		}
	}
	for body, of := range bodyModes {
		for i, m := range of() {
			for strk := -0.3; strk <= 0.8; strk += 0.01 {
				if got := bodyStruck(&m, strk); got < strikeFloor-1e-9 || got > 1.0001 {
					t.Fatalf("%s: overtone %d struck at %.2f is at %v", body, i+1, strk, got)
				}
			}
		}
	}
}

// A string is what it was, whichever way it is said.
func TestAStringIsTheRestOfBody(t *testing.T) {
	was, now := stateBase, stateBase
	was.Body = ""
	a, b := was.Partials(57, 24000), now.Partials(57, 24000)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("partial %d is %v and %v", i, a[i], b[i])
		}
	}
	if s := now.State(); s != "" {
		t.Errorf("a string is in the state: %q", s)
	}
	now.Body = BodyPlate
	if p := ParamsOfState(now.State()); p.Body != BodyPlate {
		t.Errorf("a state gives back %q", p.Body)
	}
	if p := ParamsOfState("syn-body=cheese"); p.Body != BodyString {
		t.Errorf("a body there is not gives %q", p.Body)
	}
}

func TestSwayAtRestLeavesABodyAlone(t *testing.T) {
	for _, body := range Bodies {
		for _, dest := range LFODests {
			for n := 1; n <= 12; n++ {
				for _, strk := range []float64{0, 0.125, 0.5} {
					if f := PartialFactor(body, dest, n, strk, 0); f != 1 && (strk > 0 || dest != LFODestStrike) {
						t.Errorf("%s: %s has overtone %d at %v at rest", body, dest, n, f)
					}
				}
			}
		}
	}
	// Moved by the strike, it is what it is struck there.
	at := stateBase
	at.Body, at.Uni = BodyDrum, 0
	to := at
	to.Strk = at.Strk + swayStrike*0.5
	a, b := at.Partials(60, 24000), to.Partials(60, 24000)
	for i := range a {
		if got := a[i].Amp * PartialFactor(BodyDrum, LFODestStrike, a[i].N, at.Strk, 0.5); math.Abs(got-b[i].Amp) > 1e-12 {
			t.Errorf("overtone %d is at %v, want %v", a[i].N, got, b[i].Amp)
		}
	}
}

func BenchmarkPlateWorkedOut(b *testing.B) {
	for b.Loop() {
		plateModes()
	}
}

func BenchmarkBodyNote(b *testing.B) {
	p := stateBase
	p.Body = BodyPlate
	for b.Loop() {
		p.Partials(60, 24000)
	}
}
