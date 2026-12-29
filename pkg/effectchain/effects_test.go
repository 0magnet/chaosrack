package effectchain

import (
	"math"
	"testing"
)

// settled is the last second of what name, with sets, makes of three seconds of
// a sine of hz at 0.3.
func settled(name string, sets map[int]float64, hz, rate float64) []float32 {
	return after(NewChain(rate), alone(name, sets), &Sides{}, hz, rate)
}

func after(c *Chain, s *Settings, sides *Sides, hz, rate float64) []float32 {
	n := int(3 * rate)
	l, r := make([]float32, n), make([]float32, n)
	for i := range l {
		l[i] = float32(0.3 * math.Sin(turn*hz*float64(i)/rate))
	}
	copy(r, l)
	c.Run(s, sides, l, r)
	return l[n-int(rate):]
}

// decibels is how loud a sine of hz comes out of the effect, against going in.
func decibels(name string, sets map[int]float64, hz, rate float64) float64 {
	return 20 * math.Log10(level(settled(name, sets, hz, rate), hz, rate)/0.3+1e-9)
}

func TestTheFilterHasItsEdgeWhereFreqIs(t *testing.T) {
	for _, rate := range testRates {
		for kind, want := range [][3]float64{{0, -3, -24}, {-12, 0, -12}, {-24, -3, 0}} {
			// With this resonance the edge is 3 dB down, as Butterworth's is.
			sets := map[int]float64{FilterKind: float64(kind), FilterCutoff: 1000, FilterDepth: 0, FilterResonance: (2 - math.Sqrt2) / 1.9}
			gain := -20 * math.Log10(1-0.4*sets[FilterResonance])
			for i, hz := range []float64{250, 1000, 4000} {
				if got := decibels("filter", sets, hz, rate) + gain; math.Abs(got-want[i]) > 3 {
					t.Errorf("kind %d at %g: %g Hz is at %.1f dB, want about %g", kind, rate, hz, got, want[i])
				}
			}
		}
	}
}

// The filter's edge goes as far as DPTH says and as often as RATE.
func TestTheFilterSweeps(t *testing.T) {
	const rate = 48000.0
	c, s := NewChain(rate), alone("filter", map[int]float64{FilterCutoff: 1000, FilterDepth: 0.5, FilterRate: 1, FilterResonance: 0})
	l := make([]float32, 2*int(rate))
	for i := range l {
		l[i] = float32(0.3 * math.Sin(turn*2000*float64(i)/rate))
	}
	c.Run(s, &Sides{}, l, make([]float32, len(l)))
	// The sine is at the top a quarter of a second in, and at the bottom half a
	// second on.
	at := func(seconds float64) float64 {
		return level(l[int((seconds-0.05)*rate):int((seconds+0.05)*rate)], 2000, rate)
	}
	if top, low := at(1.25), at(1.75); top < 5*low {
		t.Errorf("2 kHz is at %.3f with the edge up and %.3f with it down", top, low)
	}
}

// Six stages leave three notches, where they are half a turn late in all.
func TestThePhasersNotches(t *testing.T) {
	for _, rate := range testRates {
		for _, back := range []float64{0, 0.6} {
			sets := map[int]float64{PhaserDepth: 0, PhaserCenter: 900, PhaserFeedback: back}
			edge := math.Tan(math.Pi * 900 / rate)
			for _, odd := range []float64{1, 3, 5} {
				hz := math.Atan(edge*math.Tan(math.Pi*odd/12)) * rate / math.Pi
				if got := decibels("phaser", sets, hz, rate); got > -30 {
					t.Errorf("at %g with FBK %g the notch at %.0f Hz is %.1f dB", rate, back, hz, got)
				}
			}
			between := math.Atan(edge*math.Tan(math.Pi*2/12)) * rate / math.Pi
			if got := decibels("phaser", sets, between, rate); got < -1 {
				t.Errorf("at %g with FBK %g it is %.1f dB between two notches", rate, back, got)
			}
		}
	}
}

// A copy 2 ms late leaves notches at 250 Hz, 750 Hz, 1250 Hz.
func TestTheFlangersNotches(t *testing.T) {
	for _, rate := range testRates {
		sets := map[int]float64{FlangerDepth: 0, FlangerTime: 2, FlangerFeedback: 0}
		for _, hz := range []float64{250, 750, 1250} {
			if got := decibels("flanger", sets, hz, rate); got > -30 {
				t.Errorf("at %g the notch at %g Hz is %.1f dB", rate, hz, got)
			}
			if got := decibels("flanger", sets, hz+250, rate); got < -0.5 {
				t.Errorf("at %g it is %.1f dB between two notches, at %g Hz", rate, got, hz+250)
			}
		}
	}
}

// Four bits are eight steps up and eight down, and RATE is how often the sound
// is one of them anew.
func TestTheCrushersStepsAndRate(t *testing.T) {
	const rate = 48000.0
	x := settled("crusher", map[int]float64{CrusherBits: 4, CrusherRate: 4000}, 110, rate)
	steps, changes := map[float64]bool{}, map[int]bool{}
	for i, v := range x {
		step := float64(v) / 0.3 * 8
		// The loudness the steps are of falls a little from peak to peak.
		if math.Abs(step-math.Round(step)) > 0.1 {
			t.Fatalf("%g is on no step", v)
		}
		steps[math.Round(step)] = true
		if i > 0 && v != x[i-1] {
			changes[i%12] = true
		}
	}
	if len(steps) != 17 || len(changes) != 1 {
		t.Errorf("%d steps, want 17, and samples taken at %d places in 12, want 1", len(steps), len(changes))
	}
}

// Every partial moves by the same hertz, up or down, and nothing of it is left
// where it was.
func TestTheShifterShiftsEveryPartialAlike(t *testing.T) {
	for _, rate := range testRates {
		for _, by := range []float64{150, -90} {
			for _, hz := range []float64{300, 600, 2400} {
				x := settled("shifter", map[int]float64{ShifterHertz: by}, hz, rate)
				moved, stayed, other := level(x, hz+by, rate), level(x, hz, rate), level(x, hz-by, rate)
				if moved < 0.28 || stayed > 0.01 || other > 0.01 {
					t.Errorf("%g Hz by %g at %g: %.3f where it goes, %.3f where it was, %.3f the other way", hz, by, rate, moved, stayed, other)
				}
			}
		}
	}
}

// A piece is heard as many times as REPS says.
func TestTheStutterPlaysAPieceAgain(t *testing.T) {
	const rate, size = 48000.0, 4800
	c, s := NewChain(rate), alone("stutter", map[int]float64{StutterTime: 0.1, StutterTimes: 3})
	l, r := sounding("noise", rate, 0, 48000), sounding("noise", rate, 0, 48000)
	in := sounding("noise", rate, 0, 48000)
	c.Run(s, &Sides{}, l, r)
	const join = 200
	for lap := range 9 {
		for i := join; i < size; i += 7 {
			at := lap*size + i
			if at < 3*size {
				continue // it is still coming in
			}
			if want := in[lap/3*3*size+i]; l[at] != want {
				t.Fatalf("sample %d of lap %d is %g, want the piece's %g", i, lap, l[at], want)
			}
		}
	}
}

// A sine multiplied by a model that is a sine is the two sums and differences,
// and one the model has no signal for passes as it is.
func TestTheModelMultiplies(t *testing.T) {
	for _, rate := range testRates {
		n := int(3 * rate)
		sides := &Sides{}
		for k := range sides.Model {
			sides.Model[k] = make([]float32, n)
			for i := range n {
				sides.Model[k][i] = float32(0.2 * math.Sin(turn*[]float64{70, 110, 130}[k]*float64(i)/rate))
			}
		}
		for pair, by := range []float64{70, 110, 130} {
			x := after(NewChain(rate), alone("model", map[int]float64{ModelSignals: float64(pair)}), sides, 500, rate)
			up, down, was := level(x, 500+by, rate), level(x, 500-by, rate), level(x, 500, rate)
			if up < 0.2 || down < 0.2 || was > 0.01 {
				t.Errorf("SIG %d at %g: %.3f above, %.3f below, %.3f where it was", pair, rate, up, down, was)
			}
		}
		if x := settled("model", nil, 500, rate); math.Abs(level(x, 500, rate)-0.3) > 1e-3 {
			t.Errorf("with no model's signal the sound is at %.3f, not 0.3", level(x, 500, rate))
		}
	}
}

// The Keys are heard where the sound is loud, and nowhere else.
func TestTheVocoderSpeaksWithTheKeys(t *testing.T) {
	const rate = 48000.0
	n := int(3 * rate)
	keys := make([]float32, n)
	for i := range keys {
		for _, hz := range []float64{200, 400, 800, 1600, 3200} {
			keys[i] += float32(0.1 * math.Sin(turn*hz*float64(i)/rate))
		}
	}
	sides := &Sides{Keys: [2][]float32{keys, keys}}
	for _, hz := range []float64{390, 1650} {
		x := after(NewChain(rate), alone("vocoder", nil), sides, hz, rate)
		near, far := level(x, 400, rate), level(x, 1600, rate)
		if hz > 1000 {
			near, far = far, near
		}
		if near < 0.05 || far > near/5 || level(x, hz, rate) > near/5 {
			t.Errorf("a sound at %g Hz has the Keys at %.3f there and %.3f elsewhere, and itself at %.3f", hz, near, far, level(x, hz, rate))
		}
	}
	quiet := make([]float32, n)
	c := NewChain(rate)
	c.Run(alone("vocoder", nil), sides, quiet, make([]float32, n))
	if p := loudest(quiet); p > 1e-3 {
		t.Errorf("with no sound the Keys are heard at %g", p)
	}
}

// With the Keys silent the chord last held is what speaks.
func TestTheVocoderHasAChordOfItsOwn(t *testing.T) {
	const rate = 48000.0
	c, s := NewChain(rate), alone("vocoder", nil)
	s.ChordSet([]int{69}) // A, 440 Hz, and its octaves
	n := int(3 * rate)
	l := sounding("noise", rate, 0, n)
	c.Run(s, &Sides{}, l, sounding("noise", rate, 0, n))
	x := l[n-int(rate):]
	if on, off := level(x, 880, rate), level(x, 700, rate); on < 8*off {
		t.Errorf("the chord's 880 Hz is at %.4f and 700 Hz at %.4f", on, off)
	}
}

// A tap sets the strings ringing at the chord's notes, for as long as RING.
func TestTheStringsRingAtTheChord(t *testing.T) {
	for _, rate := range testRates {
		for _, tone := range []float64{0.2, 1} {
			c, s := NewChain(rate), alone("strings", map[int]float64{StringsRing: 2, StringsTone: tone})
			s.ChordSet([]int{57, 64}) // A 220 Hz and E 329.63 Hz
			n := int(3 * rate)
			l, r := make([]float32, n), make([]float32, n)
			tap := int(rate / 2)
			for i := range int(rate / 20) {
				l[tap+i] = sounding("noise", rate, i, 1)[0]
				r[tap+i] = l[tap+i]
			}
			c.Run(s, &Sides{}, l, r)
			ringing := l[int(rate):int(2*rate)]
			for _, hz := range []float64{220, 329.628} {
				best, at := 0.0, 0.0
				for cents := -30.0; cents <= 30; cents++ {
					if v := level(ringing, hz*math.Pow(2, cents/1200), rate); v > best {
						best, at = v, cents
					}
				}
				if math.Abs(at) > 3 || best < 10*level(ringing, hz*1.08, rate) {
					t.Errorf("at %g with TONE %g: %g Hz rings at %.4f, %+.0f cents off", rate, tone, hz, best, at)
				}
			}
			early, late := level(l[int(rate):int(1.5*rate)], 220, rate), level(l[int(2*rate):int(2.5*rate)], 220, rate)
			if fell := 20 * math.Log10(early/late); fell < 24 || fell > 45 {
				t.Errorf("at %g with TONE %g it falls by %.0f dB in a second, want 30 or a little more", rate, tone, fell)
			}
			if !c.Ringing() {
				t.Error("the chain does not say it still rings")
			}
		}
	}
}

// pitchHeard is the loudest hertz near want in x, in cents from it.
func pitchHeard(x []float32, want, rate float64) (loud, cents float64) {
	for by := -60.0; by <= 60; by += 2 {
		if v := level(x, want*math.Pow(2, by/1200), rate); v > loud {
			loud, cents = v, by
		}
	}
	return loud, cents
}

func TestThePitchAndItsHarmony(t *testing.T) {
	for _, rate := range testRates {
		for _, tune := range []float64{-12, -5, 0, 7, 12} {
			for _, hz := range []float64{220, 987} {
				x := settled("pitch", map[int]float64{PitchTune: tune, PitchHarmony: 0}, hz, rate)
				if loud, cents := pitchHeard(x, hz*semitones(tune), rate); loud < 0.24 || math.Abs(cents) > 4 {
					t.Errorf("%g Hz by %g at %g is at %.3f, %+.0f cents off", hz, tune, rate, loud, cents)
				}
			}
		}
		x := settled("pitch", map[int]float64{PitchTune: 0, PitchHarmony: 7}, 330, rate)
		if one, two := level(x, 330, rate), level(x, 330*semitones(7), rate); one < 0.18 || two < 0.18 {
			t.Errorf("at %g the note is at %.3f and its fifth at %.3f", rate, one, two)
		}
	}
}

// The harmony keeps its distance from the note PITCH gives, as far as two octaves
// from the sound, and nothing is left at that distance from the sound itself.
func TestTheHarmonyFollowsThePitch(t *testing.T) {
	for _, rate := range testRates {
		for _, k := range []struct{ tune, harmony float64 }{{5, 7}, {-5, 7}, {12, 12}, {-12, -12}, {7, -5}, {12, 4}} {
			const hz = 440.0
			x := settled("pitch", map[int]float64{PitchTune: k.tune, PitchHarmony: k.harmony}, hz, rate)
			for _, at := range []float64{k.tune, k.tune + k.harmony} {
				if loud, cents := pitchHeard(x, hz*semitones(at), rate); loud < 0.17 || math.Abs(cents) > 4 {
					t.Errorf("PITCH %g HARMONY %g at %g: %+g semitones is at %.3f, %+.0f cents off", k.tune, k.harmony, rate, at, loud, cents)
				}
			}
			if k.harmony != k.tune && k.tune+k.harmony != 0 {
				if old := level(x, hz*semitones(k.harmony), rate); old > 0.05 {
					t.Errorf("PITCH %g HARMONY %g at %g: the sound's own %+g is there at %.3f", k.tune, k.harmony, rate, k.harmony, old)
				}
			}
		}
	}
}

// Counted from the sound, the harmony stays where it is as PITCH turns, and is
// sample for sample what it was before it could be counted from the pitch.
func TestTheHarmonyOfTheSoundStays(t *testing.T) {
	for _, rate := range testRates {
		for _, k := range []struct{ tune, harmony float64 }{{5, 7}, {-5, 7}, {7, -5}, {12, 4}} {
			const hz = 440.0
			x := settled("pitch", map[int]float64{PitchTune: k.tune, PitchHarmony: k.harmony, PitchHarmonySource: 1}, hz, rate)
			for _, at := range []float64{k.tune, k.harmony} {
				if loud, cents := pitchHeard(x, hz*semitones(at), rate); loud < 0.17 || math.Abs(cents) > 4 {
					t.Errorf("PITCH %g HARMONY %g at %g: %+g semitones is at %.3f, %+.0f cents off", k.tune, k.harmony, rate, at, loud, cents)
				}
			}
		}
	}
	// The way it was: a voice at each ratio, neither held back further than one
	// within an octave of the sound's own speed needs.
	for _, ratio := range []float64{0.5, 0.75, 1, 1.5, 2} {
		p := newPitch(48000)
		if near, far := p.near(ratio), p.far(ratio); near != float64(p.join)+4 || far != near+pitchRunSeconds*48000 {
			t.Errorf("a voice at %g stays between %g and %g samples behind", ratio, near, far)
		}
	}
}

// With PITCH or HARMONY alone the two ways are the same sound.
func TestTheHarmonysSourceIsHeardOnlyWithBoth(t *testing.T) {
	for _, k := range []struct{ tune, harmony float64 }{{0, 7}, {5, 0}} {
		sets := map[int]float64{PitchTune: k.tune, PitchHarmony: k.harmony}
		one := settled("pitch", sets, 440, 48000)
		sets[PitchHarmonySource] = 1
		for i, v := range settled("pitch", sets, 440, 48000) {
			if math.Abs(float64(v-one[i])) > 1e-6 {
				t.Errorf("PITCH %g HARMONY %g: sample %d is %g from the pitch and %g from the sound", k.tune, k.harmony, i, one[i], v)
				break
			}
		}
	}
}

// A frozen moment goes on, at its pitch and its loudness, once the sound is
// another or over.
func TestTheFreezeHolds(t *testing.T) {
	for _, rate := range testRates {
		c, s := NewChain(rate), alone("freeze", nil)
		n := int(3 * rate)
		l, r := make([]float32, n), make([]float32, n)
		for i := range int(rate / 2) {
			l[i] = float32(0.3 * math.Sin(turn*440.7*float64(i)/rate))
			r[i] = float32(0.2 * math.Sin(turn*1000*float64(i)/rate))
		}
		c.Run(s, &Sides{}, l, r)
		for side, x := range [][]float32{l[2*int(rate):], r[2*int(rate):]} {
			hz, loud := []float64{440.7, 1000}[side], []float64{0.3, 0.2}[side]
			if got := level(x, hz, rate); math.Abs(got-loud) > 0.1*loud {
				t.Errorf("at %g side %d holds %g Hz at %.3f, not %.3f", rate, side, hz, got, loud)
			}
			if p := power(x) * math.Sqrt2; math.Abs(p-loud) > 0.12*loud {
				t.Errorf("at %g side %d is %.3f in all, not %.3f", rate, side, p, loud)
			}
		}
	}
}

// With EVRY up the moment is taken again.
func TestTheFreezeIsTakenAgain(t *testing.T) {
	const rate = 48000.0
	n := int(3 * rate)
	for _, every := range []float64{0, 1} {
		l := make([]float32, n)
		for i := range l {
			hz := 300.0
			if i > n/2 {
				hz = 700
			}
			l[i] = float32(0.3 * math.Sin(turn*hz*float64(i)/rate))
		}
		NewChain(rate).Run(alone("freeze", map[int]float64{FreezeEvery: every}), &Sides{}, l, make([]float32, n))
		x := l[n-int(rate/4):]
		if first, second := level(x, 300, rate), level(x, 700, rate); (second > first) != (every > 0) {
			t.Errorf("with EVRY %g the first sound is at %.3f and the second at %.3f", every, first, second)
		}
	}
}

// The grains are at TUNE, and go on for a while when the sound is over.
func TestTheGrainsAreTunedAndTrail(t *testing.T) {
	for _, rate := range testRates {
		for _, tune := range []float64{-12, 0, 12} {
			c, s := NewChain(rate), alone("grains", map[int]float64{GrainsTune: tune, GrainsMix: 1, GrainsSize: 200, GrainsSpray: 1})
			n := int(3 * rate)
			l, r := make([]float32, n), make([]float32, n)
			for i := range int(2 * rate) {
				l[i] = float32(0.3 * math.Sin(turn*600*float64(i)/rate))
				r[i] = l[i]
			}
			c.Run(s, &Sides{}, l, r)
			x := l[int(rate):int(2*rate)]
			want := 600 * semitones(tune)
			near := 0.0
			for by := -6.0; by <= 6; by++ {
				near = math.Hypot(near, level(x, want+by, rate))
			}
			if off := level(x, want*1.2, rate); near < 0.08 || off > near/10 {
				t.Errorf("at %g with TUNE %g: %.3f at %g Hz and %.3f beside", rate, tune, near, want, off)
			}
			if p := power(l[int(2.1*rate):int(2.5*rate)]); p < 0.01 {
				t.Errorf("at %g the grains are gone with the sound, at %.4f", rate, p)
			}
		}
	}
}

// Stopped, the tape runs down in TIME and is silent. Let go, it is back at the
// sound as it comes in.
func TestTheTapeStopsAndStarts(t *testing.T) {
	for _, rate := range testRates {
		c, s := NewChain(rate), alone("tape", map[int]float64{TapeWobble: 0, TapeTime: 1})
		at := 0
		run := func(seconds float64) []float32 {
			n := int(seconds * rate)
			l := make([]float32, n)
			for i := range l {
				l[i] = float32(0.3 * math.Sin(turn*500*float64(at+i)/rate))
			}
			at += n
			c.Run(s, &Sides{}, l, make([]float32, n))
			return l
		}
		if x := run(1); level(x[len(x)/2:], 500, rate) < 0.29 {
			t.Errorf("at %g a tape that runs as it should plays 500 Hz at %.3f", rate, level(x, 500, rate))
		}
		s.Knobs[TapeStop] = 1
		run(0.45)
		// Half way down it runs at half speed.
		half := run(0.1)
		if a, b := level(half, 250, rate), level(half, 500, rate); a < 3*b {
			t.Errorf("at %g half way down 250 Hz is at %.3f and 500 Hz at %.3f", rate, a, b)
		}
		run(0.6)
		if p := loudest(run(0.3)); p > 1e-6 {
			t.Errorf("at %g a tape that stands still is heard at %g", rate, p)
		}
		s.Knobs[TapeStop] = 0
		run(0.5)
		if x := run(0.5); level(x, 500, rate) < 0.29 {
			t.Errorf("at %g once it runs again 500 Hz is at %.3f", rate, level(x, 500, rate))
		}
	}
}

// Backwards, a sound that rises falls.
func TestTheTapePlaysBackwards(t *testing.T) {
	const rate = 48000.0
	c, s := NewChain(rate), alone("tape", map[int]float64{TapeWobble: 0, TapeTime: 1, TapeBackwards: 1})
	n := int(4 * rate)
	l := make([]float32, n)
	phase := 0.0
	for i := range l {
		phase += (300 + 100*float64(i)/rate) / rate
		l[i] = float32(0.3 * math.Sin(turn*phase))
	}
	c.Run(s, &Sides{}, l, make([]float32, n))
	loudestAt := func(x []float32) (at float64) {
		best := 0.0
		for hz := 200.0; hz < 800; hz += 2 {
			if v := level(x, hz, rate); v > best {
				best, at = v, hz
			}
		}
		return at
	}
	// It rises by 100 Hz a second, so a tenth of a second backwards is 10 Hz
	// down, but for where one piece goes over into the next.
	fell, windows := 0, 0
	for at := 1.0; at < 3.7; at += 0.1 {
		a, b := loudestAt(l[int(at*rate):int((at+0.1)*rate)]), loudestAt(l[int((at+0.1)*rate):int((at+0.2)*rate)])
		windows++
		if math.Abs(a-b-10) <= 4 {
			fell++
		}
	}
	if fell*4 < windows*3 {
		t.Errorf("the pitch falls as it should in %d of %d tenths of a second", fell, windows)
	}
}

// WOBL is how far the pitch goes, and RATE how often.
func TestTheTapeWobbles(t *testing.T) {
	const rate = 48000.0
	straight := settled("tape", map[int]float64{TapeWobble: 0}, 1000, rate)
	wobbled := settled("tape", map[int]float64{TapeWobble: 0.5, TapeRate: 2}, 1000, rate)
	if a, b := level(straight, 1000, rate), level(wobbled, 1000, rate); a < 0.29 || b > a/2 {
		t.Errorf("1 kHz is at %.3f with no wobble and %.3f with some", a, b)
	}
}

func TestTheChordIsFilledUp(t *testing.T) {
	s := NewSettings()
	if !s.ChordSet([]int{76, 57, 57}) || s.ChordSet([]int{57, 76}) || s.ChordSet(nil) {
		t.Error("the chord does not say when it is another")
	}
	want := []float64{220, 659.255, 440, 1318.51, 880, 0}
	for i, hz := range want[:5] {
		if math.Abs(s.Chord[i]-hz) > 0.01 {
			t.Errorf("place %d is %g Hz, not %g", i, s.Chord[i], hz)
		}
	}
}

// A note that is one of theirs, held on, does not have the strings build up.
func TestTheStringsHoldDownTheirOwnNote(t *testing.T) {
	for _, rate := range testRates {
		c, s := NewChain(rate), alone("strings", nil)
		s.ChordSet([]int{57, 61, 64})
		heard := after(c, s, &Sides{}, 220, rate)
		if by := 20 * math.Log10(level(heard, 220, rate)/0.3); by < 0 || by > 4 {
			t.Errorf("at %g a steady A comes out %+.1f dB louder", rate, by)
		}
	}
}
