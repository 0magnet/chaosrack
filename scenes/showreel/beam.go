package main

import "math"

// The beam's own sound: in the first and the last part what is heard is the
// figure itself, x on the left and y on the right.

const sampleRate = 48000

// beamLoud is how loud the beam's sound is for the figure it draws, and the
// scope's gain makes up for it.
const beamLoud = 0.42

// The pitches the beam sings, in Hz. The word goes round at a quarter of the
// ring's, two octaves down.
const (
	ringHz = 220.0
	wordHz = 55.0
)

// knot is a figure of two sines in a just ratio, as a chord's two notes, for
// so many beats.
type knot struct {
	x, y  float64 // Hz
	phase float64 // of y, in rounds: where the figure is widest open
	beats float64
}

// knots go through A minor, F and C a beat each, then through G and E twice
// as fast. Each is a hair out of tune, which rolls it slowly over.
var knots = []knot{
	{220, 440.4, 0, 1}, {220, 330.4, 0, 1}, // A and its octave, A with E
	{174.61, 436.9, 0, 1}, {261.63, 349.2, 0, 1}, // F with A, C with F
	{261.63, 392.9, 0, 1}, {261.63, 327.5, 0, 1}, // C with G, C with E
	{196, 588.4, 0.25, 1}, {293.66, 489.9, 0.25, 1}, // G with D, D with B
	{329.63, 494.9, 0, 0.5}, {329.63, 412.5, 0, 0.5}, // E with B, E with G sharp
	{246.94, 659.0, 0, 0.5}, {329.63, 494.9, 0, 0.5}, // B with E, E with B
	{247.22, 412.5, 0.25, 0.5}, {164.81, 494.9, 0.25, 0.5}, // B with G sharp, E with B
	{329.63, 577.4, 0, 0.5}, {329.63, 412.5, 0, 0.5}, // E with D, E with G sharp
}

// beam is the path oscillator: where it is in its rounds, and for which
// sample that is, so that a seek starts it anew.
type beam struct {
	next  int64
	ring  float64
	word  float64
	knots [2]float64
	knot  int
}

// play adds the beam's sound to l and r from sample at on.
func (b *beam) play(at int64, l, r []float32) {
	if at != b.next {
		*b = beam{knot: -1}
	}
	b.next = at + int64(len(l))
	for i := range l {
		beat := float64(at+int64(i)) / sampleRate * bpm / 60
		x, y := b.sample(beat)
		l[i] += float32(beamLoud * x)
		r[i] += float32(beamLoud * y)
	}
}

func (b *beam) sample(beat float64) (x, y float64) {
	switch {
	case beat < ringFrom:
		x, y = b.spot()
		jx, jy := tick(beat)
		return x + jx, y + jy
	case beat < wordFrom:
		return b.figure(beat)
	case beat < dropFrom:
		return b.write(beat)
	case beat >= nameFrom && beat < nameUntil:
		return b.writeName(beat)
	case beat >= ringAgainFrom:
		return b.last(beat)
	}
	return 0, 0
}

// spot is the beam at rest: a ring so small it is a dot, and a hum one hardly
// hears.
func (b *beam) spot() (x, y float64) {
	s, c := b.round(&b.ring, ringHz)
	return 0.012 * c, 0.012 * s
}

// ticks are the beats the spot jumps on, and the way it goes.
var ticks = map[int][2]float64{1: {-0.5, 0.25}, 2: {0.5, 0.4}, 3: {0.1, -0.6}}

// jump is a spot thrown out and swinging back, t seconds after.
func jump(t float64, way [2]float64) (x, y float64) {
	if t < 0 || t > 0.42 {
		return 0, 0
	}
	a := min(t/0.0006, 1) * math.Exp(-t/0.075)
	s, c := math.Sincos(2 * math.Pi * 190 * t)
	return a * (way[0]*c - 0.35*way[1]*s), a * (way[1]*c + 0.35*way[0]*s)
}

func tick(beat float64) (x, y float64) {
	n := math.Floor(beat)
	return jump((beat-n)*60/bpm, ticks[int(n)])
}

func (b *beam) round(phase *float64, hz float64) (s, c float64) {
	*phase = math.Mod(*phase+hz/sampleRate, 1)
	return math.Sincos(2 * math.Pi * *phase)
}

// figure is the ring, and then a knot for each beat.
func (b *beam) figure(beat float64) (x, y float64) {
	if beat < knotsFrom {
		grow := 0.024 + 0.976*smooth((beat-ringFrom)/1.5)
		s, c := b.round(&b.ring, ringHz)
		grow *= 1 - smooth((beat-knotsFrom+0.06)/0.06)
		return 0.5 * grow * c, 0.5 * grow * s
	}
	i, f := 0, beat-knotsFrom
	for i < len(knots)-1 && f >= knots[i].beats {
		f -= knots[i].beats
		i++
	}
	k := knots[i]
	if i != b.knot {
		b.knot, b.knots = i, [2]float64{0, k.phase}
	}
	sx, _ := b.round(&b.knots[0], k.x)
	sy, _ := b.round(&b.knots[1], k.y)
	a := 0.56 * smooth(f/0.04) * (1 - smooth((f-k.beats+0.05)/0.05)) * (0.8 + 0.2*math.Exp(-f*4))
	return a * sx, a * sy
}

// The rack's name, on a line and as a block that fills the picture.
var (
	nameLine  = letteringOf("CHAOSRACK")
	nameBlock = letteringOf("CHAOS", "RACK")
)

// harmonicsAt is how many harmonics the word has at beat.
func harmonicsAt(beat float64) float64 {
	f := (beat - wordFrom) / (wordFull - wordFrom)
	return math.Pow(harmonicMost, min(max(f, 0), 1))
}

// write is the ring growing overtones until it is the word, held, and gone
// into the spot on the last beat before the drop.
func (b *beam) write(beat float64) (x, y float64) {
	b.word = math.Mod(b.word+wordHz/sampleRate, 1)
	p := nameLine.point(b.word, harmonicsAt(beat))
	s, c := math.Sincos(2 * math.Pi * b.word)
	ring := complex(0.5*c, 0.5*s)
	m := smooth((beat - wordFrom) / 5)
	p = ring*complex(1-m, 0) + p*complex(0.86*m, 0)
	if beat >= wordShakes {
		q := beat - wordShakes
		p *= complex(1+0.10*math.Sin(2*math.Pi*8*q)*math.Exp(-2*q), 0.07*math.Sin(2*math.Pi*12*q))
	}
	a := smooth((beat-wordFrom)/0.05) * (1 - smooth((beat-wordFolds)/0.75))
	return real(p) * a, imag(p) * a
}

// nameLoud is how much louder than the rest of the beam's sound the name is
// where it stands against the whole band.
const nameLoud = 1.5

// writeName is the name on the hardest hit of all, whole at once, shaken by
// each half bar, and then taken apart overtone by overtone, down to a ring.
func (b *beam) writeName(beat float64) (x, y float64) {
	b.word = math.Mod(b.word+wordHz/sampleRate, 1)
	gone := smooth((beat - nameUndo) / (nameUntil - nameUndo - 0.25))
	p := nameBlock.point(b.word, math.Pow(harmonicMost, 1-gone))
	s, c := math.Sincos(2 * math.Pi * b.word)
	m := smooth((gone - 0.55) / 0.45)
	p = complex(0.76*real(p), 1.03*imag(p))*complex(1-m, 0) + complex(0.42*c, 0.6*s)*complex(m, 0)
	if beat < nameUndo {
		q := math.Mod(beat-nameFrom, 2)
		p *= complex(1-0.12*math.Exp(-5*q)*math.Cos(2*math.Pi*3*q), 0.09*math.Sin(2*math.Pi*4*q)*math.Exp(-4*q))
	}
	a := nameLoud * smooth((beat-nameFrom)/0.01) * (1 - smooth((beat-nameUntil+0.2)/0.2))
	return real(p) * a, imag(p) * a
}

// last is the ring of the beginning again, shrinking into the spot, and one
// more tick.
func (b *beam) last(beat float64) (x, y float64) {
	if beat >= lastTick {
		x, y = b.spot()
		jx, jy := jump((beat-lastTick)*60/bpm, [2]float64{0.4, 0.5})
		gone := 1 - smooth((beat-keysFrom+0.5)/0.5)
		return (x + jx) * gone, (y + jy) * gone
	}
	s, c := b.round(&b.ring, ringHz)
	a := 0.5 * smooth((beat-ringAgainFrom)/0.25) * (0.024 + 0.976*(1-smooth((beat-ringShrinks)/(lastTick-1-ringShrinks))))
	return a * c, a * s
}

// smooth is 0 to 1 as f goes from 0 to 1, slow at both ends.
func smooth(f float64) float64 {
	f = min(max(f, 0), 1)
	return f * f * (3 - 2*f)
}
