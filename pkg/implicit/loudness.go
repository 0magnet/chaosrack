package implicit

import "math"

// Loudness is how loud a sound has been over its last moments, 0..1, for a
// ripple that goes out from the center.
//
// A wave of the sound itself cannot be seen to go anywhere: it moves on by more
// than its own length between two frames. How loud the sound is does, a ring
// for each beat and each syllable. The bass is measured apart from the rest and
// the louder of the two counts, each against its own recent loudest, so that a
// voice makes rings beside a bass and a quiet song as well as a loud one.
type Loudness struct {
	bands  [2]loudnessBand // the bass, and what is above it
	bass   [2]float64      // the filter that parts them, in two poles
	due    float64         // how much of a step has been heard
	steps  []float32
	at     int // where the next step goes
	silent float64
	left   int // the steps until the last that was loud is forgotten
}

// Silent reports whether all that is kept is silence.
func (l *Loudness) Silent() bool { return l.left <= 0 }

// loudnessNone is what is no ripple at all.
const loudnessNone = 1e-3

// loudnessBand is one band: the loudest sample of the step being heard, the
// loudness following it, and the recent loudest.
type loudnessBand struct{ step, now, most float64 }

const (
	loudnessRate    = 240 // steps a second
	loudnessSeconds = 6   // how long they are kept
	// loudnessBass parts the bass from the rest: under a voice's lowest notes.
	loudnessBass = 160.0
	// loudnessRise and loudnessFall are how long the loudness takes, in seconds:
	// a drum's stroke is a sharp ring, and between two syllables it is down.
	loudnessRise = 0.006
	loudnessFall = 0.09
	// loudnessForget is how long the recent loudest takes to be forgotten.
	loudnessForget = 4.0
	// loudnessLeast is the loudest a sound is measured against at the least, so
	// that hiss is no ripple, and loudnessApart the same of a band beside the other.
	loudnessLeast = 0.01
	loudnessApart = 0.1
	// loudnessPause is how long nothing may come before it is silence.
	loudnessPause = 0.1
)

// Hear takes the next samples, at rate a second.
func (l *Loudness) Hear(x []float32, rate int) {
	if len(x) == 0 || rate <= 0 {
		return
	}
	l.silent = 0
	k := 1 - math.Exp(-2*math.Pi*loudnessBass/float64(rate))
	for _, v := range x {
		l.bass[0] += k * (float64(v) - l.bass[0])
		l.bass[1] += k * (l.bass[0] - l.bass[1])
		l.bands[0].step = max(l.bands[0].step, math.Abs(l.bass[1]))
		l.bands[1].step = max(l.bands[1].step, math.Abs(float64(v)-l.bass[0]))
		if l.due += loudnessRate / float64(rate); l.due >= 1 {
			l.due--
			l.step()
		}
	}
}

// Advance is dt seconds gone by, in which Hear was given what there was.
func (l *Loudness) Advance(dt float64) {
	if l.silent += dt; l.silent < loudnessPause || dt <= 0 {
		return
	}
	for l.due += dt * loudnessRate; l.due >= 1; l.due-- {
		l.step()
	}
}

// step keeps how loud the step just heard was.
func (l *Loudness) step() {
	if l.steps == nil {
		l.steps = make([]float32, loudnessRate*loudnessSeconds)
	}
	rise, fall := math.Exp(-1/(loudnessRise*loudnessRate)), math.Exp(-1/(loudnessFall*loudnessRate))
	forget := math.Exp(-1 / (loudnessForget * loudnessRate))
	for i := range l.bands {
		b := &l.bands[i]
		k := fall
		if b.step > b.now {
			k = rise
		}
		b.now, b.step = b.step+(b.now-b.step)*k, 0
		b.most = max(b.most*forget, b.now)
	}
	loud := 0.0
	least := max(loudnessLeast, loudnessApart*max(l.bands[0].most, l.bands[1].most))
	for _, b := range l.bands {
		loud = max(loud, b.now/max(b.most, least))
	}
	if l.left = max(l.left-1, 0); loud > loudnessNone {
		l.left = len(l.steps)
	}
	l.steps[l.at] = float32(loud)
	l.at = (l.at + 1) % len(l.steps)
}

// ringEdge is how far the edge of a ring is spread at the least, in the
// drawing's units: sharper than a few of the grid's cells, it is a staircase.
const ringEdge = 0.12

// Ring is how loud it was when the ring now at this distance from the center set
// out, at speed units a second.
func (l *Loudness) Ring(distance, speed float64) float64 {
	sum, all := 0.0, 0.0
	for i := -3.0; i <= 3; i++ {
		w := 4 - math.Abs(i)
		sum += w * l.At((distance+i*ringEdge/3)/speed)
		all += w
	}
	return sum / all
}

// At is how loud it was so many seconds ago.
func (l *Loudness) At(ago float64) float64 {
	p := max(ago, 0) * loudnessRate
	i := int(p)
	if i+2 > len(l.steps) {
		return 0
	}
	n := len(l.steps)
	a, b := l.steps[(l.at-1-i+n)%n], l.steps[(l.at-2-i+2*n)%n]
	return float64(a) + float64(b-a)*(p-float64(i))
}
