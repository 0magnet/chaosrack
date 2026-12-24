package keysynth

import "math"

// A mouth held over the notes: four resonances side by side, where a tenor's
// vowels have theirs, moved from one vowel to the next.

// vowelFormant is a resonance: its pitch, its width in hertz, and its level in
// decibels.
type vowelFormant struct{ hz, width, level float64 }

// vowels are ah, eh and ee, from the Csound manual's table of formant values,
// tenor a, e and i.
var vowels = [3][VowelFormants]vowelFormant{
	{{650, 80, 0}, {1080, 90, -6}, {2650, 120, -7}, {2900, 130, -8}},
	{{400, 70, 0}, {1700, 80, -14}, {2600, 100, -12}, {3200, 120, -14}},
	{{290, 40, 0}, {1870, 90, -15}, {2800, 100, -18}, {3250, 120, -20}},
}

const (
	// VowelFormants is how many resonances there are.
	VowelFormants = 4
	// vowelGain makes up for what a mouth takes from the notes.
	vowelGain = 2.5
	// VowelBreath is how much of a note passes the mouth as it is, for one over
	// all of its resonances not to be lost: turned over, as it then adds to the
	// second of them, by which a vowel is known.
	VowelBreath = 0.15
	// vowelWiden widens the resonances, for a note between two of its own
	// tones to be heard.
	vowelWiden = 1.6
)

// VowelCoefs are a resonance's: what goes in now, less what did two samples
// ago, and what came out one and two samples ago.
type VowelCoefs [VowelFormants][3]float64

// VowelCoefs is the mouth at Mouth, at sr samples a second.
func (t Voicing) VowelCoefs(sr float64) (out VowelCoefs) {
	at := min(max(t.Mouth, 0), 1) * float64(len(vowels)-1)
	i := min(int(at), len(vowels)-2)
	share := at - float64(i)
	mix := func(a, b float64) float64 { return a + (b-a)*share }
	for n := range out {
		a, b := vowels[i][n], vowels[i+1][n]
		hz := a.hz * math.Pow(b.hz/a.hz, share)
		// The bandpass of the Audio EQ Cookbook, its peak at 1.
		sin, cos := math.Sincos(2 * math.Pi * hz / sr)
		alpha := sin * vowelWiden * mix(a.width, b.width) / (2 * hz)
		gain := vowelGain * math.Pow(10, mix(a.level, b.level)/20)
		if n%2 == 1 {
			gain = -gain // or two neighbors cancel between them
		}
		out[n] = [3]float64{gain * alpha / (1 + alpha), 2 * cos / (1 + alpha), -(1 - alpha) / (1 + alpha)}
	}
	return out
}

// vowelSide is what the resonances of one side hold.
type vowelSide struct {
	out    [VowelFormants][2]float64
	x1, x2 float64
}

func (s *vowelSide) next(c *VowelCoefs, x float64) float64 {
	in, sum := x-s.x2, 0.0
	s.x2, s.x1 = s.x1, x
	for n := range c {
		o := &s.out[n]
		y := c[n][0]*in + c[n][1]*o[0] + c[n][2]*o[1]
		o[1], o[0] = o[0], y
		sum += y
	}
	return sum
}

// vowelSound is a mouth at work. Its coefficients glide, which leaves a
// resonance a resonance: what lies between two stable ones is stable.
type vowelSound struct {
	heard float64
	coefs VowelCoefs
	sides [2]vowelSide
}

func (v *vowelSound) resting(p Voicing) bool { return p.Vowel <= 0 && v.heard == 0 }

// run puts p on l, and on r if there is one.
func (v *vowelSound) run(p Voicing, sr, glide float64, l, r []float32) {
	if v.resting(p) {
		v.sides = [2]vowelSide{}
		return
	}
	to := p.VowelCoefs(sr)
	if v.heard == 0 {
		v.coefs = to
	}
	for i := range l {
		for n := range to {
			for k := range to[n] {
				v.coefs[n][k] += (to[n][k] - v.coefs[n][k]) * glide
			}
		}
		v.heard = stereoToward(v.heard, p.Vowel, glide)
		x := float64(l[i])
		l[i] = float32(x + v.heard*(v.sides[0].next(&v.coefs, x)-(1+VowelBreath)*x))
		if r != nil {
			x = float64(r[i])
			r[i] = float32(x + v.heard*(v.sides[1].next(&v.coefs, x)-(1+VowelBreath)*x))
		}
	}
}
