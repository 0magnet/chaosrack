package keysynth

import "math"

// Voicing is what is done to an instrument's notes together, before their room:
// a drive that flattens the peaks of the sum and a fold that turns them back.
// Each is from 0, off, to 1.
type Voicing struct {
	Drive, Fold float64
	// Sync is how far above the first oscillator the second is, in semitones,
	// while the first restarts it, or 0 for not. Ring is the level of the two
	// multiplied (wavepair.go).
	Sync, Ring float64
	// Vowel is how much the notes go through a mouth (vowel.go), and Mouth its
	// shape, from ah at 0 by way of eh to ee at 1.
	Vowel, Mouth float64
	// Feed is the level of the feedback patch (feed.go). It is no part of a
	// State.
	Feed float64
}

const (
	// ToneKnee is the level the drive and the fold leave as loud as it was, a
	// note or so.
	ToneKnee = 0.5
	// toneDriveMost and toneFoldMost are how far they turn the sound up.
	toneDriveMost = 40
	toneFoldMost  = 16
	// ToneLeast is a gain as good as none.
	ToneLeast = 1e-3
	// ToneGlide is the time constant they follow their knobs with.
	ToneGlide = 0.01
)

// Bends reports whether the drive or the fold is up.
func (t Voicing) Bends() bool { return t.Drive > 0 || t.Fold > 0 }

// Shapes reports whether the notes go through any of it.
func (t Voicing) Shapes() bool { return t.Bends() || t.Vowel > 0 }

// Gains is how far the drive and the fold turn the sound up.
func (t Voicing) Gains() (drive, fold float64) {
	return max(math.Pow(toneDriveMost, t.Drive)-1, ToneLeast), max(toneFoldMost*math.Pow(t.Fold, 1.5), ToneLeast)
}

// toneCurve is the level x bent by a drive and a fold of those gains, down
// again by driveDown and foldDown (toneDown).
func toneCurve(x, drive, driveDown, fold, foldDown float64) float64 {
	return math.Sin(fold*math.Tanh(drive*x)*driveDown) * foldDown
}

// toneDown is what follows a gain, so that ToneKnee is as loud as it was. With
// a small gain it undoes it.
func toneDown(gain float64) float64 { return ToneKnee / math.Tanh(gain*ToneKnee) }

// Curve is the level that comes out for the level x.
func (t Voicing) Curve(x float64) float64 {
	if !t.Bends() {
		return x
	}
	drive, fold := t.Gains()
	return toneCurve(x, drive, toneDown(drive), fold, toneDown(fold))
}

// A curve makes tones far above the sound it bends, which would fold back as
// noise, so it is drawn on four samples for each that is heard.
// The filters that make four samples of one and one of four are half bands of
// two chains of allpasses, coefficient by turns in the one and in the other:
// 70 dB down past 0.255 of the rate, and 80 dB past 0.275 for the second, which
// has room.
var (
	toneHalfNear = []float64{0.07711507983241622, 0.2659685265210946, 0.4820706250610472, 0.6651041532634957, 0.7968204713315797, 0.8841015085506159, 0.9412514277740471, 0.9820054141886075}
	toneHalfFar  = []float64{0.06029739095712437, 0.21597144456092948, 0.4125907203610563, 0.6043586264658363, 0.7727156537429234, 0.9238861386532906}
)

// ToneHalves is the two filters' coefficients.
func ToneHalves() (near, far []float64) { return toneHalfNear, toneHalfFar }

// toneHalf is one half band at work: an allpass's last input and output by
// coefficient.
type toneHalf struct{ x, y [8]float64 }

// chains runs a through the one chain and b through the other.
func (h *toneHalf) chains(coef []float64, a, b float64) (float64, float64) {
	for i := 0; i < len(coef); i += 2 {
		y := (a-h.y[i])*coef[i] + h.x[i]
		h.x[i], h.y[i], a = a, y, y
		y = (b-h.y[i+1])*coef[i+1] + h.x[i+1]
		h.x[i+1], h.y[i+1], b = b, y, y
	}
	return a, b
}

// toneBend is a curve at work on the bent samples of one side. A sample is the
// curve's average on the way from the last one (Parker, Zavalishin and Le Bivic,
// Reducing the Aliasing of Nonlinear Waveshaping Using Continuous-Time
// Convolution, DAFx-16), which takes most of the noise off a steep one.
type toneBend struct{ x, area float64 }

func (c *toneBend) next(x float64, at, areaAt func(float64) float64) float64 {
	area, d := areaAt(x), x-c.x
	y := 0.0
	if math.Abs(d) < 1e-5 {
		y = at(x - d/2)
	} else {
		y = (area - c.area) / d
	}
	c.x, c.area = x, area
	return y
}

// toneSide is the state of one side of the sound.
type toneSide struct {
	up, down    [2]toneHalf
	drive, fold toneBend
}

// ToneSound is a Voicing sounding, on one side or on two. The page runs the same
// steps in its audio thread (attractor's keystone_js.go).
type ToneSound struct {
	glide               float64
	bent                float64 // how much of the bent sound is heard
	driveDown, foldDown float64
	driveNow, foldNow   float64
	sides               [2]toneSide
	vowel               vowelSound
	rate                float64
	two                 bool
}

// NewToneSound is a tone at rest, at sr samples a second.
func NewToneSound(sr float64) *ToneSound {
	return &ToneSound{glide: LevelGlideShare(sr, ToneGlide), rate: sr}
}

// Resting reports whether p leaves the sound as it is.
func (s *ToneSound) Resting(p Voicing) bool {
	return !p.Bends() && s.bent == 0 && s.vowel.resting(p)
}

// Run puts p on the sound in l, and in r if there is one, both of them sums of
// notes turned down to levels.
func (s *ToneSound) Run(p Voicing, levels []float64, l, r []float32) {
	s.bend(p, levels, l, r)
	s.vowel.run(p, s.rate, s.glide, l, r)
}

// bend is the drive and the fold.
func (s *ToneSound) bend(p Voicing, levels []float64, l, r []float32) {
	if !p.Bends() && s.bent == 0 {
		s.sides = [2]toneSide{}
		return
	}
	if two := r != nil; two != s.two {
		if s.two = two; two {
			s.sides[1] = s.sides[0]
		}
	}
	bent := 0.0
	if p.Bends() {
		bent = 1
	}
	drive, fold := p.Gains()
	if s.bent == 0 {
		s.driveNow, s.foldNow = drive, fold
		s.driveDown, s.foldDown = toneDown(drive), toneDown(fold)
	}
	for i := range l {
		if s.driveNow != drive {
			s.driveNow = stereoToward(s.driveNow, drive, s.glide)
			s.driveDown = toneDown(s.driveNow)
		}
		if s.foldNow != fold {
			s.foldNow = stereoToward(s.foldNow, fold, s.glide)
			s.foldDown = toneDown(s.foldNow)
		}
		s.bent = stereoToward(s.bent, bent, s.glide)
		level := max(levels[i], ToneLeast)
		l[i] = float32(level * s.next(&s.sides[0], float64(l[i])/level))
		if s.two {
			r[i] = float32(level * s.next(&s.sides[1], float64(r[i])/level))
		}
	}
}

// next is one side's next sample, x being the notes' sum.
func (s *ToneSound) next(c *toneSide, x float64) float64 {
	bend := func(x float64) float64 {
		if s.driveNow > ToneLeast {
			x = c.drive.next(s.driveNow*x, math.Tanh, toneTanhArea) * s.driveDown
		}
		if s.foldNow > ToneLeast {
			x = c.fold.next(s.foldNow*x, math.Sin, toneSinArea) * s.foldDown
		}
		return x
	}
	var two [2]float64
	two[0], two[1] = c.up[0].chains(toneHalfNear, x, x)
	for i, x := range two {
		a, b := c.up[1].chains(toneHalfFar, x, x)
		a = bend(a)
		a, b = c.down[1].chains(toneHalfFar, bend(b), a)
		two[i] = (a + b) / 2
	}
	a, b := c.down[0].chains(toneHalfNear, two[1], two[0])
	return x + s.bent*((a+b)/2-x)
}

// toneTanhArea and toneSinArea are the areas under the two curves from 0, where a
// toneBend starts.
func toneTanhArea(x float64) float64 {
	x = math.Abs(x)
	return x + math.Log1p(math.Exp(-2*x)) - math.Ln2
}
func toneSinArea(x float64) float64 { return 1 - math.Cos(x) }

// field is Params.Field for the Voice module's knobs.
func (t *Voicing) field(id string) *float64 {
	switch id {
	case "syn-feed":
		return &t.Feed
	case "syn-vowl":
		return &t.Vowel
	case "syn-mout":
		return &t.Mouth
	case "syn-sync":
		return &t.Sync
	case "syn-ring":
		return &t.Ring
	case "syn-driv":
		return &t.Drive
	case "syn-fold":
		return &t.Fold
	}
	return nil
}
