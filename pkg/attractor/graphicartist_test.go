package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// traceBeforeSources is Trace as it was before the oscillators took sources,
// kept to hold the defaults to it.
func traceBeforeSources(g *GraphicArtist, steps int, put func(i int, x, y, z float64)) {
	invN := 0.0
	if steps > 1 {
		invN = 1 / float64(steps-1)
	}
	const q = math.Pi / 4
	const scale = 1.5
	const dQuad = math.Pi / 2
	span := 2 * math.Pi
	for i := range steps {
		t := float64(i)*invN*span + float64(g.phase)
		a := gaWave(g.waveA, t)
		b := gaWave(g.waveB, t*float64(g.harmB))
		d := gaWave(g.waveD, t*float64(g.harmD)+dQuad)
		cp := gaWave(g.waveC, t*float64(g.harmC)+q)
		cm := gaWave(g.waveC, t*float64(g.harmC)-q)
		env := float64(g.levelB) * b
		x := (float64(g.levelD)*d + env*cm) * scale
		y := (float64(g.levelA)*a + env*cp) * scale
		z := env * (cp - cm) * 0.7 * scale
		put(i, x, y, z)
	}
}

func gaPoints(g *GraphicArtist, steps int) [][3]float64 {
	p := make([][3]float64, steps)
	g.Trace(steps, func(i int, x, y, z float64) { p[i] = [3]float64{x, y, z} })
	return p
}

// At the defaults the first frame is the figure as it was before the sources
// and the slips, bit for bit, and with the slips at 0 every frame is, at
// every waveform and harmonic the old knobs reach.
func TestTheGraphicArtistDefaultsAreTheOldFigure(t *testing.T) {
	for _, set := range [][2]any{{"", 0}, {"ga-wa", 1}, {"ga-wb", 1}, {"ga-wc", 1}, {"ga-wd", 1}, {"ga-hb", 5}, {"ga-hc", 31}, {"ga-hd", 3}} {
		for _, still := range []bool{false, true} {
			g := NewGraphicArtist()
			if id := set[0].(string); id != "" {
				g.Set(id, float32(set[1].(int)))
			}
			frames := 1
			if still {
				gaSlipsOff(g)
				frames = 3
			}
			for f := range frames {
				g.Drift(float64(f*7), 1)
				want := make([][3]float64, 2000)
				traceBeforeSources(g, len(want), func(i int, x, y, z float64) { want[i] = [3]float64{x, y, z} })
				got := gaPoints(g, len(want))
				for i := range got {
					if got[i] != want[i] {
						t.Fatalf("%v still %v frame %d point %d: %v, was %v", set, still, f, i, got[i], want[i])
					}
				}
			}
		}
	}
}

// gaSlipsOff sets every slip to 0.
func gaSlipsOff(g *GraphicArtist) {
	for _, id := range []string{"ga-slb", "ga-slc", "ga-sld"} {
		g.Set(id, 0)
	}
}

// Out of the box each of B, C and D slips against A at its own gentle rate,
// faster at a faster SPEED, so the figure moves.
func TestTheGraphicArtistSlipsByDefault(t *testing.T) {
	g := NewGraphicArtist()
	first := gaPoints(g, 1000)
	g.Drift(60, 1) // a second
	for k, hz := range []float64{gaSlipB, gaSlipC, gaSlipD} {
		if want := 2 * math.Pi * hz; math.Abs(g.drift[k]-want) > 1e-6 {
			t.Errorf("oscillator %c slipped %g rad in a second, not %g", 'B'+k, g.drift[k], want)
		}
	}
	g.phase = 0 // the slips alone
	if after := gaPoints(g, 1000); after[300] == first[300] {
		t.Error("a second of slip did not move the figure")
	}
	fast := NewGraphicArtist()
	fast.Drift(60, 2)
	if math.Abs(fast.drift[2]-2*g.drift[2]) > 1e-9 {
		t.Errorf("at twice the speed D slipped %g, not twice %g", fast.drift[2], g.drift[2])
	}
	// Each slip on its own moves the figure.
	for _, id := range []string{"ga-slb", "ga-slc", "ga-sld"} {
		s := NewGraphicArtist()
		gaSlipsOff(s)
		s.Set(id, 0.1)
		a := gaPoints(s, 1000)
		gaDriftHeld(s, 60)
		if b := gaPoints(s, 1000); a[300] == b[300] {
			t.Errorf("%s alone did not move the figure", id)
		}
	}
}

// gaGens are four generators at fixed settings, for the sources.
func gaGens(v [4]audiosrc.GenVoice) GraphicArtistFeeds {
	return GraphicArtistFeeds{Gen: func(i int) audiosrc.GenVoice { return v[i] }}
}

// A generator on a whole harmonic of A, synced, draws what the internal
// oscillator of the same wave does there.
func TestAGeneratorOnAHarmonicIsTheInternalOscillator(t *testing.T) {
	for _, c := range []struct {
		id, src string
		harm    float32
		wave    int
		ga      float32
	}{
		{"ga-hd", "ga-wd", 1, audiosrc.WaveTriangle, 0},
		{"ga-hb", "ga-wb", 2, audiosrc.WaveTriangle, 0},
		{"ga-hc", "ga-wc", 12, audiosrc.WaveTriangle, 0},
		{"ga-hd", "ga-wd", 3, audiosrc.WaveSquare, 1},
	} {
		in := NewGraphicArtist()
		in.Set(c.id, c.harm)
		in.Set("ga-w"+c.id[4:], c.ga)
		gen := NewGraphicArtist()
		gen.Set(c.id, c.harm)
		gen.Set(c.src, gaSourceKnob(gaSrcGen1+1)) // Gen 2
		gen.FeedsSet(gaGens([4]audiosrc.GenVoice{1: {Wave: c.wave, Freq: gaHzA * float64(c.harm), Amp: 1, On: true}}))
		in.Drift(3, 1)
		gen.Drift(3, 1)
		a, b := gaPoints(in, 3001), gaPoints(gen, 3001)
		off := 0
		for i := range a {
			for k := range 3 {
				if math.Abs(a[i][k]-b[i][k]) > 1e-9 {
					off++ // a square's edge can fall either side of a rounding
				}
			}
		}
		if off > 12 {
			t.Errorf("%s on a generator at harmonic %g: %d coordinates differ from the internal oscillator's", c.src, c.harm, off)
		}
	}
}

// A generator in A's place sets the frequency the others are harmonics of.
func TestAGeneratorInAsPlaceSetsTheSpan(t *testing.T) {
	g := NewGraphicArtist()
	g.Set("ga-wa", gaSourceKnob(gaSrcGen1))
	g.Set("ga-wb", gaSourceKnob(gaSrcGen1+1))
	g.FeedsSet(gaGens([4]audiosrc.GenVoice{
		{Wave: audiosrc.WaveTriangle, Freq: 100, Amp: 1, On: true},
		{Wave: audiosrc.WaveTriangle, Freq: 200, Amp: 1, On: true},
	}))
	if r := g.ratio(1, g.hzA()); r != 2 {
		t.Fatalf("Gen 2 at 200 Hz against Gen 1 at 100 Hz is harmonic %g, not 2", r)
	}
	want := gaPoints(NewGraphicArtist(), 1000)
	got := gaPoints(g, 1000)
	for i := range got {
		for k := range 3 {
			if math.Abs(got[i][k]-want[i][k]) > 1e-9 {
				t.Fatalf("point %d: %v, the internal figure %v", i, got[i], want[i])
			}
		}
	}
}

// Running free, an oscillator off a whole harmonic rolls against A, a
// little each frame and continuously; synced, the same one holds still.
func TestAFreeOscillatorDriftsContinuously(t *testing.T) {
	g := NewGraphicArtist()
	g.Set("ga-yd", 0)
	gaSlipsOff(g)
	g.Set("ga-hd", 1.01)
	var last float64
	for f := range 200 {
		g.Drift(1, 1)
		step := math.Remainder(g.drift[2]-last, 2*math.Pi)
		if want := 2 * math.Pi * 0.01; math.Abs(step-want) > 1e-6 {
			t.Fatalf("frame %d: D moved %g rad against A, not %g", f, step, want)
		}
		last = g.drift[2]
	}
	g.Set("ga-hd", 1)
	before := gaPoints(g, 500)
	gaDriftHeld(g, 1) // the global drift held back, so only D could move
	if after := gaPoints(g, 500); after[100] != before[100] {
		t.Fatal("D on a whole free harmonic moved")
	}
	g.Set("ga-hd", 1.01)
	a := gaPoints(g, 500)
	gaDriftHeld(g, 1)
	b := gaPoints(g, 500)
	moved := math.Abs(a[100][0] - b[100][0])
	if moved == 0 || moved > 0.1 {
		t.Fatalf("D at 1.01 moved the figure %g in a frame, wanted a small roll", moved)
	}
	// Synced, the same detuned generator holds the figure still.
	s := NewGraphicArtist()
	gaSlipsOff(s)
	s.Set("ga-wd", gaSourceKnob(gaSrcGen1))
	s.FeedsSet(gaGens([4]audiosrc.GenVoice{{Wave: audiosrc.WaveSine, Freq: 60.6, Amp: 1, On: true}}))
	gaDriftHeld(s, 1)
	a = gaPoints(s, 500)
	gaDriftHeld(s, 5)
	if b = gaPoints(s, 500); a[100] != b[100] {
		t.Fatal("a synced generator moved")
	}
}

// gaTone is a steady sine at hz, n samples, starting at phase ph.
func gaTone(n int, hz, ph float64) []float32 {
	x := make([]float32, n)
	for i := range x {
		x[i] = float32(0.3 * math.Sin(2*math.Pi*hz*float64(i)/48000+ph))
	}
	return x
}

// The rack's signal, synced, is triggered at a rising zero crossing, so a
// steady tone draws the same figure frame after frame wherever it is caught.
func TestTheAudioTriggerHoldsASteadyTone(t *testing.T) {
	var ph float64
	g := NewGraphicArtist()
	g.Set("ga-wd", gaSourceKnob(gaSrcRackL))
	g.FeedsSet(GraphicArtistFeeds{SampleRate: 48000, Rack: func(n int) (l, r []float32) {
		x := gaTone(n, 180, ph)
		return x, x
	}})
	var first [][3]float64
	for f := range 20 {
		ph = float64(f) * 1.234 // caught at a different point each frame
		p := gaPoints(g, 400)
		if f == 0 {
			first = p
			continue
		}
		for i := range p {
			if math.Abs(p[i][0]-first[i][0]) > 1e-3 {
				t.Fatalf("frame %d point %d: x %g, first frame %g", f, i, p[i][0], first[i][0])
			}
		}
	}
	// Scaled to its peak: the 0.3 tone reaches full scale.
	o := g.oscillator(3, gaHzA)
	m := 0.0
	for _, v := range o.buf {
		m = max(m, math.Abs(v))
	}
	if math.Abs(m-1) > 1e-3 {
		t.Fatalf("the tone's peak scaled to %g, not 1", m)
	}
	// Free, the window is not triggered, and it rolls.
	g.Set("ga-yd", 0)
	ph = 0
	a := gaPoints(g, 400)
	ph = 1
	if b := gaPoints(g, 400); math.Abs(a[50][0]-b[50][0]) < 1e-3 {
		t.Fatal("free, the tone did not roll")
	}
}

// gaPhaseOf is the phase of x against a sine at hz sampled h apart, over
// whole cycles of its second half.
func gaPhaseOf(x []float64, hz, h float64) float64 {
	var s, c float64
	for j := len(x) / 2; j < len(x); j++ {
		w := 2 * math.Pi * hz * float64(j) * h
		s += x[j] * math.Sin(w)
		c += x[j] * math.Cos(w)
	}
	return math.Atan2(c, s) * 180 / math.Pi
}

// The article's networks shift C by +45° (C9-R24) and −45° (C10-R25), each
// at its own design frequency.
func TestTheRCNetworksAre45DegreesAtTheirDesignFrequencies(t *testing.T) {
	for _, c := range []struct {
		tau, want float64
		lead      bool
	}{{gaTauLead, 45, true}, {gaTauLag, -45, false}} {
		hz := 1 / (2 * math.Pi * c.tau)
		h := 1 / (hz * 400)
		x := make([]float64, 400*40)
		for j := range x {
			x[j] = math.Sin(2 * math.Pi * hz * float64(j) * h)
		}
		y := make([]float64, len(x))
		gaLowPass(x, h, c.tau, y)
		if c.lead {
			for j := range y {
				y[j] = x[j] - y[j]
			}
		}
		if got := gaPhaseOf(y, hz, h); math.Abs(got-c.want) > 0.1 {
			t.Errorf("at %.1f Hz the network shifts %.3f°, not %g°", hz, got, c.want)
		}
	}
	// And the lag holds even sampled far below its corner's Nyquist rate.
	hz := 1 / (2 * math.Pi * gaTauLag)
	h := 1 / 48000.0
	x := make([]float64, 4800)
	for j := range x {
		x[j] = math.Sin(2 * math.Pi * 3000 * float64(j) * h)
	}
	y := make([]float64, len(x))
	gaLowPass(x, h, gaTauLag, y)
	if got, want := gaPhaseOf(y, 3000, h), -math.Atan(3000/hz)*180/math.Pi; math.Abs(got-want) > 0.5 {
		t.Errorf("the lag at 3 kHz shifts %.3f°, not %.3f°", got, want)
	}
}

// With the RC split, the carrier's two phases come from the networks, so
// the depth changes with C's frequency.
func TestTheRCSplitMovesWithC(t *testing.T) {
	depth := func(harm float32) float64 {
		g := NewGraphicArtist()
		g.Set("ga-ps", 1)
		g.Set("ga-hc", harm)
		g.Set("ga-wc", 0)
		z := 0.0
		for _, p := range gaPoints(g, 4000) {
			z = max(z, math.Abs(p[2]))
		}
		return z
	}
	lo, hi := depth(6), depth(30)
	if !(lo > 1.5*hi) {
		t.Fatalf("depth at C = 360 Hz %g, at 1800 Hz %g: the split did not narrow as C rose", lo, hi)
	}
}

// gaDriftHeld drifts g by frames with its global drift held back, so only
// the free oscillators move.
func gaDriftHeld(g *GraphicArtist, frames float64) {
	ph := g.phase
	g.Drift(frames, 1)
	g.phase = ph
}

// gaSourceKnob is where a wave knob puts source src in an oscillator's place.
func gaSourceKnob(src int) float32 {
	return float32(src - gaSrcGen1 + len(gaWaveInternal))
}
