package harmony

import (
	"math"
	"testing"
)

func sphereHear(s *Sphere, seconds float64, sound []float32) {
	for i := range int(seconds * 60) {
		from := i * 800 % len(sound)
		s.Hear(sound[from:from+800], 48000)
		s.Advance(1.0 / 60)
	}
}

func TestSphereSilence(t *testing.T) {
	s := NewSphere()
	surfaceFinite(t, "never heard", s.Surface(), s.Reach()+1e-3)
	sphereHear(s, 1, make([]float32, 48000))
	surfaceFinite(t, "silence", s.Surface(), s.Reach()+1e-3)
	if len(s.layers) != 0 || s.live.light != 0 {
		t.Errorf("silence left %d chords and a light of %v", len(s.layers), s.live.light)
	}
}

func TestChordTurns(t *testing.T) {
	for _, c := range []struct {
		name string
		keys []int
		want int
	}{
		{"one note", []int{60}, 1}, {"octave", []int{60, 72}, 1}, {"fifth", []int{60, 67}, 2},
		{"major", []int{60, 64, 67}, 4}, {"seventh", []int{60, 64, 67, 70}, 4}, {"diminished", []int{60, 63, 66}, 5},
		{"minor", []int{60, 63, 67}, 6}, {"four fifths", []int{60, 65, 67}, 6},
	} {
		on := classes(c.keys...)
		if got := chordTurns(&on, 0); got != c.want {
			t.Errorf("%s winds %d times, not %d", c.name, got, c.want)
		}
	}
}

// ribbonApart is the farthest any of a ribbon is from all of another.
func ribbonApart(a, b *ribbon) float64 {
	most := 0.0
	for _, w := range [2][2]*ribbon{{a, b}, {b, a}} {
		for _, p := range w[0].at {
			near := math.Inf(1)
			for _, q := range w[1].at {
				near = min(near, math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2]))
			}
			most = max(most, near)
		}
	}
	return most
}

// inTune is a second of notes in whole-number ratios to low hertz, each with
// six overtones, bright of them.
func inTune(low, bright float64, ratios ...float64) []float32 {
	out := make([]float32, 48000)
	for i := range out {
		for _, r := range ratios {
			for h := 1.0; h <= 6; h++ {
				out[i] += float32(0.1 * math.Pow(bright, h-1) * math.Sin(2*math.Pi*low*r*h*float64(i)/48000+h))
			}
		}
	}
	return out
}

// A chord held in tune stands still, is the same in another key, and is not
// another chord's.
func TestSphereChords(t *testing.T) {
	hold := func(low float64, ratios ...float64) *Sphere {
		s := NewSphere()
		sphereHear(s, 1.2, inTune(low, 0.4, ratios...))
		return s
	}
	c := hold(260, 1, 5.0/4, 3.0/2)
	was := c.live.copied()
	sphereHear(c, 0.55, inTune(260, 0.4, 1, 5.0/4, 3.0/2))
	if d := ribbonApart(&was, &c.live); d > 0.1 {
		t.Errorf("C major held moved by %v", d)
	}
	if d := ribbonApart(&was, &hold(292, 1, 5.0/4, 3.0/2).live); d > 0.25 {
		t.Errorf("D major's ribbon is %v from C major's", d)
	}
	if d := ribbonApart(&was, &hold(260, 1, 6.0/5, 3.0/2).live); d < 0.3 {
		t.Errorf("C minor's ribbon is only %v from C major's", d)
	}
}

// The ribbon is the sound itself: a brighter tone of the same note is another
// ribbon in the same place, and noise on it moves it.
func TestSphereDrawsTheSound(t *testing.T) {
	hold := func(bright, noise float64) *Sphere {
		s := NewSphere()
		sound := inTune(260, bright, 1)
		seed := uint32(1)
		for i := range sound {
			seed = seed*1664525 + 1013904223
			sound[i] += float32(noise * (float64(seed)/(1<<32) - 0.5))
		}
		sphereHear(s, 1, sound)
		return s
	}
	pure, bright, noisy := hold(0.01, 0), hold(0.8, 0), hold(0.01, 0.1)
	if d := ribbonApart(&pure.live, &bright.live); d < 0.3 {
		t.Errorf("a bright tone's ribbon is only %v from a pure one's", d)
	}
	if d := ribbonApart(&pure.live, &noisy.live); d < 0.1 {
		t.Errorf("with noise the ribbon is only %v from without", d)
	}
	if pure.live.lowest != bright.live.lowest || pure.live.octave != bright.live.octave {
		t.Errorf("one note lies in two places: %d, %d", pure.live.lowest, bright.live.lowest)
	}
}

// A sound with no note in it is drawn, in a place no note has, and is not kept.
func TestSphereDrawsASoundWithNoNote(t *testing.T) {
	s := NewSphere()
	sound := make([]float32, 48000)
	seed := uint32(1)
	for i := range sound {
		seed = seed*1664525 + 1013904223
		sound[i] = float32(0.3 * (float64(seed)/(1<<32) - 0.5))
	}
	sphereHear(s, 1, sound)
	if s.live.lowest != noNote || s.live.light < 0.5 || len(s.live.at) < ribbonFine {
		t.Errorf("noise is %d points of note %d, lit %v", len(s.live.at), s.live.lowest, s.live.light)
	}
	surfaceFinite(t, "noise", s.Surface(), s.Reach()+1e-3)
	sphereHear(s, 1, make([]float32, 48000))
	if len(s.layers) != 0 || s.live.light != 0 {
		t.Errorf("after it %d chords are kept, and it is lit %v", len(s.layers), s.live.light)
	}
}

func TestSphereRemembers(t *testing.T) {
	s := NewSphere()
	for _, keys := range [][]int{{60, 64, 67}, {57, 60, 64}, {53, 57, 60}, {60, 64, 67}} {
		sphereHear(s, 1, piano(0, 48000, 0.1, keys...))
	}
	sphereHear(s, 1.5, make([]float32, 48000))
	if len(s.layers) != 3 {
		t.Fatalf("three chords, one of them twice, are %d layers", len(s.layers))
	}
	if last := s.layers[2]; last.chord != classes(60, 64, 67) {
		t.Errorf("the newest layer is %v", last.chord)
	}
	surfaceFinite(t, "remembered", s.Surface(), s.Reach()+1e-3)
	s.Keep = 1
	s.Advance(1.0 / 60)
	s.Advance(1.0 / 60)
	if len(s.layers) != 1 {
		t.Errorf("keeping 1, %d layers are left", len(s.layers))
	}
	s.Fade = 5
	for range 6 * 60 {
		s.Advance(1.0 / 60)
	}
	if len(s.layers) != 0 {
		t.Errorf("after the fade %d layers are left", len(s.layers))
	}
}

// A chord cut off is remembered as it stood, not as it unwound while its notes
// fell away one after another.
func TestSphereRemembersTheWholeChord(t *testing.T) {
	s := NewSphere()
	sphereHear(s, 1, inTune(260, 0.4, 1, 5.0/4, 3.0/2))
	was := s.live.copied()
	sphereHear(s, 1.5, make([]float32, 48000))
	if len(s.layers) != 1 {
		t.Fatalf("one chord is %d layers", len(s.layers))
	}
	if d := ribbonApart(&was, &s.layers[0]); d > 0.02 {
		t.Errorf("the chord remembered is %v from the one that stood", d)
	}
}

// The points stay under what a 16-bit index reaches, all layers full.
func TestSphereFull(t *testing.T) {
	s := NewSphere()
	s.Keep, s.Fade = LayersMax, 600
	for i := range LayersMax + 2 {
		s.Listener = NewListener() // each chord heard afresh
		sphereHear(s, 1.5, piano(0, 72000, 0.12, 52+i, 56+i-i/12, 59+i))
	}
	if len(s.layers) < LayersMax {
		t.Errorf("%d layers of %d", len(s.layers), LayersMax)
	}
	surface := s.Surface()
	if n := len(surface.Verts) / 5; n > 1<<16-1 {
		t.Errorf("%d points", n)
	}
	t.Log(len(s.layers), "layers,", len(surface.Verts)/5, "points")
}

func BenchmarkSphere(b *testing.B) {
	s := NewSphere()
	for i := range 12 {
		sphereHear(s, 0.8, piano(0, 48000, 0.1, 48+i, 52+i, 55+i, 59+i))
	}
	for b.Loop() {
		s.Advance(1e-4)
		s.Surface()
	}
}

// Each ribbon lies wholly over the ones before it, its flat pieces too, or
// they would show through one another where they cross.
func TestSphereRibbonsLieApart(t *testing.T) {
	s := NewSphere()
	s.Wide = 12
	for _, keys := range [][]int{{60, 64, 67}, {57, 60, 64}, {53, 57, 60}, {55, 59, 62, 65}} {
		var ratios []float64
		for _, k := range keys {
			ratios = append(ratios, float64(noteTurns(k-keys[0], 6))/6)
		}
		// No sharp turns, where a wide ribbon folds.
		sound := inTune(math.Round(440*math.Pow(2, float64(keys[0]-69)/12)), 0, ratios...)
		for i := range 60 {
			s.Hear(sound[i*800:(i+1)*800], 48000)
			s.Advance(1.0 / 60)
		}
	}
	if len(s.layers) < 3 {
		t.Fatalf("%d chords are remembered", len(s.layers))
	}
	below := shell
	for i := range s.layers {
		s.verts, s.faces = nil, nil
		s.wind(&s.layers[i], 1, liftFirst+liftWhole*float64(i)/(LayersMax+1), liftOwn, 1)
		low, high := math.Inf(1), 0.0
		for f := 0; f < len(s.faces); f += 3 {
			var mid [3]float64
			for _, k := range s.faces[f : f+3] {
				for a := range mid {
					mid[a] += float64(s.verts[int(k)*5+a]) / 3 / Size
				}
			}
			r := math.Sqrt(mid[0]*mid[0] + mid[1]*mid[1] + mid[2]*mid[2])
			low, high = min(low, r), max(high, r)
		}
		if low <= below {
			t.Errorf("ribbon %d dips to %.5f, under the %.5f of the one before", i, low, below)
		}
		below = high
	}
}

// A knob turns past the ends of its range: a width far past it made strips
// until the memory was gone.
func TestSphereWidePastItsRange(t *testing.T) {
	s := NewSphere()
	sphereHear(s, 1, piano(0, 48000, 0.1, 60, 64, 67))
	s.Wide = 12
	most := len(s.Surface().Verts)
	s.Wide = 5000
	if n := len(s.Surface().Verts); n > most {
		t.Errorf("a width of 5000 makes %d numbers, one of 12 makes %d", n, most)
	}
	s.Wide = -5000
	surfaceFinite(t, "a width below its range", s.Surface(), s.Reach()+1e-3)
}
