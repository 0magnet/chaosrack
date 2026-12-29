package effectchain

import (
	"math"
	"testing"
)

var testRates = []float64{24000, 44100, 48000}

// opened is each effect alone, about as the rack opens it.
var opened = []struct {
	name string
	on   int
	sets map[int]float64
}{
	{"filter", FilterOn, map[int]float64{FilterCutoff: 800, FilterResonance: 0.6, FilterRate: 0.3, FilterDepth: 0.6}},
	{"phaser", PhaserOn, map[int]float64{PhaserRate: 0.4, PhaserDepth: 0.7, PhaserFeedback: 0.5, PhaserCenter: 800, PhaserWidth: 0.3}},
	{"flanger", FlangerOn, map[int]float64{FlangerRate: 0.2, FlangerDepth: 0.7, FlangerFeedback: 0.5, FlangerTime: 3, FlangerWidth: 0.3}},
	{"crusher", CrusherOn, map[int]float64{CrusherBits: 4, CrusherRate: 6000}},
	{"shifter", ShifterOn, map[int]float64{ShifterHertz: 150}},
	{"stutter", StutterOn, map[int]float64{StutterTime: 0.12, StutterTimes: 4}},
	{"model", ModelOn, map[int]float64{ModelDepth: 1}},
	{"vocoder", VocoderOn, map[int]float64{VocoderResponse: 0.02, VocoderMix: 1}},
	{"strings", StringsOn, map[int]float64{StringsRing: 3, StringsTone: 0.6}},
	{"pitch", PitchOn, map[int]float64{PitchHarmony: 7}},
	{"freeze", FreezeOn, map[int]float64{FreezeMix: 1}},
	{"grains", GrainsOn, map[int]float64{GrainsSize: 90, GrainsDensity: 22, GrainsSpray: 0.5, GrainsMix: 0.8, GrainsWidth: 0.6}},
	{"tape", TapeOn, map[int]float64{TapeWobble: 0.5, TapeRate: 1, TapeTime: 0.8}},
}

// alone is effect name by itself, on, with sets over its opening ones.
func alone(name string, sets map[int]float64) *Settings {
	s := NewSettings()
	for _, e := range opened {
		if e.name == name {
			s.Knobs[e.on] = 1
			for k, v := range e.sets {
				s.Knobs[k] = v
			}
		}
	}
	for k, v := range sets {
		s.Knobs[k] = v
	}
	return s
}

// sounding is n samples from at of a sound with something in every part of the
// spectrum, by name.
func sounding(name string, rate float64, at, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		t := float64(at+i) / rate
		switch name {
		case "sine":
			out[i] = float32(0.4 * math.Sin(turn*330*t))
		case "low":
			out[i] = float32(0.4 * math.Sin(turn*100*t))
		case "notes":
			for k, hz := range []float64{220, 331, 447, 1230, 3110} {
				out[i] += float32(0.12 * math.Sin(turn*hz*t+float64(k)))
			}
		default: // noise, the same each time
			v := math.Sin(float64(at+i)*12.9898) * 43758.5453
			out[i] = float32(0.6 * (2*(v-math.Floor(v)) - 1))
		}
	}
	return out
}

// sidesAt is the model as a Lissajous figure and the Keys silent, n samples
// from at.
func sidesAt(rate float64, at, n int) *Sides {
	s := &Sides{}
	for c := range s.Model {
		s.Model[c] = make([]float32, n)
		for i := range n {
			s.Model[c][i] = float32(0.6 * math.Sin(turn*[]float64{61, 83, 47}[c]*float64(at+i)/rate))
		}
	}
	return s
}

// played is what the chain makes of seconds of a sound.
func played(c *Chain, s *Settings, sound string, rate, seconds float64) (l, r []float32) {
	n := int(rate * seconds)
	l, r = sounding(sound, rate, 0, n), sounding(sound, rate, 0, n)
	for at := 0; at < n; at += 128 {
		to := min(at+128, n)
		c.Run(s, sidesAt(rate, at, to-at), l[at:to], r[at:to])
	}
	return l, r
}

func loudest(x []float32) (p float64) {
	for _, v := range x {
		p = max(p, math.Abs(float64(v))) // NaN stays
	}
	return p
}

func power(x []float32) (p float64) {
	for _, v := range x {
		p += float64(v) * float64(v)
	}
	return math.Sqrt(p / float64(len(x)))
}

// level is how much of a sine of hz is in x, by a Hann window.
func level(x []float32, hz, rate float64) float64 {
	var c, s float64
	for i, v := range x {
		w := 1 - math.Cos(turn*float64(i)/float64(len(x)))
		c += w * float64(v) * math.Cos(turn*hz*float64(i)/rate)
		s += w * float64(v) * math.Sin(turn*hz*float64(i)/rate)
	}
	return 2 * math.Hypot(c, s) / float64(len(x))
}

func TestOffTheChainChangesNothing(t *testing.T) {
	s := NewSettings()
	for k := range s.Knobs {
		if !KnobSwitch(k) {
			s.Knobs[k] = 0.7
		}
	}
	c := NewChain(48000)
	l, r := played(c, s, "noise", 48000, 0.5)
	want := sounding("noise", 48000, 0, len(l))
	for i := range want {
		if l[i] != want[i] || r[i] != want[i] {
			t.Fatalf("sample %d is %g and %g, not %g", i, l[i], r[i], want[i])
		}
	}
	if c.Ringing() || !c.Resting(s) {
		t.Error("a chain with nothing on does not rest")
	}
}

// Each effect is heard, at about the loudness that went in, and once it is off
// the sound is as it was.
func TestEachEffectIsHeardAndGoneOnceOff(t *testing.T) {
	for _, rate := range testRates {
		for _, e := range opened {
			for _, sound := range []string{"notes", "noise"} {
				c, s := NewChain(rate), alone(e.name, nil)
				l, r := played(c, s, sound, rate, 2)
				in := sounding(sound, rate, 0, len(l))
				half := len(l) / 2
				var changed float64
				for i := half; i < len(l); i++ {
					changed += math.Pow(float64(l[i]-in[i]), 2) + math.Pow(float64(r[i]-in[i]), 2)
				}
				changed = math.Sqrt(changed / float64(2*half))
				was, is := power(in[half:]), power(l[half:])
				t.Logf("%5.0f %-8s %-6s changed by %.2f, %+.1f dB", rate, e.name, sound, changed/was, 20*math.Log10(is/was))
				if changed < 0.25*was {
					t.Errorf("%s at %g changes %s by only %.0f%%", e.name, rate, sound, 100*changed/was)
				}
				// The filter takes most of a noise away, as it is there to.
				if db := 20 * math.Log10(is/was); db < -9 && e.on != FilterOn || db > 6 {
					t.Errorf("%s at %g makes %s %+.1f dB louder", e.name, rate, sound, db)
				}
				s.Knobs[e.on] = 0
				c.Run(s, &Sides{}, make([]float32, int(rate/10)), make([]float32, int(rate/10)))
				if !c.Resting(s) {
					t.Errorf("%s is still up a tenth of a second after it is off", e.name)
				}
			}
		}
	}
}

// The size of the blocks makes no difference.
func TestTheBlocksDoNotMatter(t *testing.T) {
	s := NewSettings()
	for _, e := range opened {
		s.Knobs[e.on] = 1
		for k, v := range e.sets {
			s.Knobs[k] = v
		}
	}
	const rate, n = 48000.0, 24000
	var first []float32
	for _, size := range []int{n, 512, 128, 77} {
		c := NewChain(rate)
		l, r := sounding("notes", rate, 0, n), sounding("noise", rate, 0, n)
		for at := 0; at < n; at += size {
			to := min(at+size, n)
			c.Run(s, sidesAt(rate, at, to-at), l[at:to], r[at:to])
		}
		if first == nil {
			first = l
		}
		for i := range l {
			if l[i] != first[i] {
				t.Fatalf("in blocks of %d sample %d is %g, not %g", size, i, l[i], first[i])
			}
		}
	}
}

// knobMost is about the top of each knob's range, for the worst they can do.
var knobMost = map[int]float64{
	FilterKind: 2, FilterCutoff: 12000, FilterRate: 10, PhaserRate: 10, PhaserCenter: 6000, PhaserFeedback: 0.9,
	FlangerRate: 10, FlangerTime: 10, FlangerFeedback: 0.9, CrusherBits: 12, CrusherRate: 24000,
	ShifterHertz: 1000, ShifterFeedback: 0.9, StutterTime: 0.5, StutterTimes: 16, ModelSignals: 2,
	VocoderFormant: 6, VocoderResponse: 0.3, StringsRing: 12, PitchTune: 12, PitchHarmony: 12, FreezeEvery: 4,
	GrainsSize: 300, GrainsDensity: 60, GrainsTune: 12, TapeRate: 8, TapeTime: 2,
}

// Nothing builds up or breaks, wherever the knobs are and whatever comes in.
func TestTheLevelIsBounded(t *testing.T) {
	const rate, block = 48000.0, 480
	luck := chance{seed: 7}
	run := func(name string, sets func(s *Settings)) {
		c, s := NewChain(rate), NewSettings()
		for at := range int(3 * rate / block) {
			if at%40 == 0 {
				sets(s)
			}
			sound := []string{"noise", "low", "sine"}[at/40%3]
			l, r := sounding(sound, rate, at*block, block), sounding(sound, rate, at*block, block)

			sides := sidesAt(rate, at*block, block)
			sides.Keys = [2][]float32{l, r}
			c.Run(s, sides, l, r)
			for i := range l {
				if a := max(math.Abs(float64(l[i])), math.Abs(float64(r[i]))); !(a <= 1.0001) {
					t.Fatalf("%s: sample %d of block %d is %g and %g", name, i, at, l[i], r[i])
				}
			}
		}
	}
	for _, e := range opened {
		for _, top := range []float64{0, 1} {
			run(e.name, func(s *Settings) {
				s.Knobs[e.on] = 1
				for k := e.on + 1; k < KnobCount && !KnobSwitch(k); k++ {
					s.Knobs[k] = top * max(knobMost[k], 1)
				}
			})
		}
	}
	run("every knob by chance", func(s *Settings) {
		for k := range s.Knobs {
			s.Knobs[k] = luck.next() * max(knobMost[k], 1)
			if KnobSwitch(k) {
				s.Knobs[k] = math.Round(luck.next())
			}
		}
		s.ChordSet([]int{int(30 + 60*luck.next()), int(30 + 60*luck.next())})
	})
}

// What is no number, or too loud for one, comes out as a number and is over.
func TestABrokenSoundIsOverOnceItIsWhole(t *testing.T) {
	const rate, block = 48000.0, 480
	c, s := NewChain(rate), NewSettings()
	for _, e := range opened {
		s.Knobs[e.on] = 1
		for k, v := range e.sets {
			s.Knobs[k] = v
		}
	}
	for at := range 1000 {
		l, r := sounding("sine", rate, at*block, block), sounding("sine", rate, at*block, block)
		sides := sidesAt(rate, at*block, block)
		if at < 100 {
			l[3], r[7], l[9] = float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
			sides.Model[0][5], sides.Keys = float32(math.NaN()), [2][]float32{l, r}
		}
		c.Run(s, sides, l, r)
		most := chainInputMost + 1e-6
		if at > 900 {
			most = 1.0001
		}
		if a := max(loudest(l), loudest(r)); !(a <= most) {
			t.Fatalf("block %d reaches %g", at, a)
		}
	}
}

// No two samples of a slow sine are further apart while something is switched
// or turned than while each setting stands.
func TestNothingClicks(t *testing.T) {
	const rate, block = 48000.0, 128
	turns := map[string][]map[int]float64{
		"filter":  {{FilterCutoff: 3000}, {FilterKind: 1}, {FilterKind: 2}, {FilterKind: 0}, {FilterResonance: 0}, {FilterDepth: 0}},
		"phaser":  {{PhaserCenter: 2000}, {PhaserFeedback: 0}, {PhaserDepth: 0}, {PhaserWidth: 1}},
		"flanger": {{FlangerTime: 6}, {FlangerFeedback: 0}, {FlangerDepth: 0}, {FlangerWidth: 1}},
		"shifter": {{ShifterHertz: -200}, {ShifterFeedback: 0.6}},
		"stutter": {{StutterTime: 0.06}, {StutterTimes: 2}, {StutterTimes: 1}, {StutterTimes: 8}},
		"model":   {{ModelSignals: 1}, {ModelSignals: 2}, {ModelSignals: 0}, {ModelDepth: 0.3}},
		"vocoder": {{VocoderFormant: 3}, {VocoderResponse: 0.2}, {VocoderMix: 0.5}},
		"strings": {{StringsRing: 0.3}, {StringsTone: 0}, {StringsTone: 1}},
		"pitch":   {{PitchTune: 5}, {PitchTune: -7}, {PitchHarmonySource: 1}, {PitchHarmonySource: 0}, {PitchHarmony: 0}, {PitchHarmony: -5}},
		"freeze":  {{FreezeEvery: 0.2}, {FreezeMix: 0.2}, {FreezeEvery: 0}},
		"grains":  {{GrainsSize: 40}, {GrainsTune: 7}, {GrainsMix: 0.1}, {GrainsDensity: 60}, {GrainsWidth: 1}},
		"tape":    {{TapeStop: 1}, {TapeStop: 0}, {TapeBackwards: 1}, {TapeBackwards: 0}, {TapeWobble: 1}},
	}
	for name, does := range turns {
		c, s := NewChain(rate), alone(name, nil)
		on := s.Knobs
		at, last := 0, float32(0)
		run := func(seconds float64) (step float64) {
			for range int(seconds * rate / block) {
				l, r := sounding("low", rate, at, block), sounding("low", rate, at, block)
				c.Run(s, sidesAt(rate, at, block), l, r)
				at += block
				for _, v := range l {
					step = max(step, math.Abs(float64(v-last)))
					last = v
				}
			}
			return step
		}
		s.Knobs = [KnobCount]float64{}
		before := run(0.5)
		does = append([]map[int]float64{nil}, append(does, nil)...)
		for i, d := range does {
			if i == 0 {
				s.Knobs = on
			} else if d == nil {
				s.Knobs = [KnobCount]float64{}
			}
			for k, v := range d {
				s.Knobs[k] = v
			}
			turning := run(0.1)
			after := run(1.5)
			if turning > 1.6*max(before, after) {
				t.Errorf("%s: turn %d %v steps by %.4f, %.4f before and %.4f after", name, i, d, turning, before, after)
			}
			before = after
		}
	}
}

func TestTheChainAllocatesNothing(t *testing.T) {
	s := NewSettings()
	for _, e := range opened {
		s.Knobs[e.on] = 1
		for k, v := range e.sets {
			s.Knobs[k] = v
		}
	}
	c := NewChain(48000)
	l, r, sides := make([]float32, 4800), make([]float32, 4800), sidesAt(48000, 0, 4800)
	if n := testing.AllocsPerRun(20, func() { c.Run(s, sides, l, r) }); n != 0 {
		t.Errorf("a block makes %g allocations", n)
	}
}

func BenchmarkEffect(b *testing.B) {
	const block = 128
	names := []string{"off"}
	for _, e := range opened {
		names = append(names, e.name)
	}
	for _, name := range names {
		b.Run(name, func(b *testing.B) {
			c, s := NewChain(48000), alone(name, nil)
			sides := sidesAt(48000, 0, block)
			sides.Keys = [2][]float32{sounding("notes", 48000, 0, block), sounding("notes", 48000, 0, block)}
			in := sounding("notes", 48000, 0, 48000/block*block)
			l, r := make([]float32, block), make([]float32, block)
			for i := 0; b.Loop(); i = (i + block) % len(in) {
				copy(l, in[i:])
				copy(r, in[i:])
				c.Run(s, sides, l, r)
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/block, "ns/sample")
		})
	}
}
