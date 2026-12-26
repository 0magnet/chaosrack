package effectchain

import "math"

const (
	stringsLowest = 25.0  // hertz: how long the lines are
	stringsFade   = 0.006 // seconds a string takes to go quiet and be tuned again
	stringsMost   = 1.5   // how much louder than the sound they may get
)

// strings are strings the sound sets ringing, tuned to the held chord: a delay
// line each, a period long, that goes round (Karplus and Strong, Digital
// synthesis of plucked string and drum timbres, 1983).
type strings struct {
	rung [ChordSize]*resonator
	step float64
	// loud holds them down on a note that is one of theirs, which would build
	// up as long as it lasts.
	loud leveler
}

// resonator is one of them.
type resonator struct {
	past    *line
	hz, up  float64 // what it is tuned to, and how far it is let through
	late    float64
	last    float64 // what came out of the line before
	round   float64 // how much of it goes round
	in      float64
	toL     float64
	toR     float64
	damping float64
}

func newStrings(rate float64) *strings {
	s := &strings{step: 1 / (stringsFade * rate)}
	for i := range s.rung {
		at := math.Pi / 2 * (0.15 + 0.7*float64(i)/(ChordSize-1))
		s.rung[i] = &resonator{past: newLine(int(rate / stringsLowest)), toL: math.Cos(at), toR: math.Sin(at)}
	}
	return s
}

func (s *strings) start(_ *block) {
	s.loud.in = 0
	s.loud.out = 0
	for _, k := range s.rung {
		k.hz = 0
		k.up = 0
		k.past.clear()
		k.last = 0
	}
}

func (s *strings) run(b *block) {
	for i, k := range s.rung {
		k.tune(b, b.chord[i])
	}
	s.loud.fall = math.Pow(0.001, 1/(b.rate*max(b.now[StringsRing], 0.05)))
	for i := range b.n {
		x := (b.l[i] + b.r[i]) / 2
		in := max(math.Abs(b.l[i]), math.Abs(b.r[i]))
		l := 0.35 * b.l[i]
		r := 0.35 * b.r[i]
		for m, k := range s.rung {
			if k.hz == 0 {
				continue
			}
			if k.hz == b.chord[m] {
				k.up = min(1, k.up+s.step)
			} else {
				k.up = max(0, k.up-s.step)
			}
			y := k.next(x) * k.up
			l += y * k.toL
			r += y * k.toR
		}
		held := s.loud.next(stringsMost*in, max(math.Abs(l), math.Abs(r)))
		b.l[i] = l * held
		b.r[i] = r * held
	}
}

// tune puts the string on hz once it is quiet, and has it ring as the knobs say.
func (k *resonator) tune(b *block, hz float64) {
	if k.up == 0 && k.hz != hz {
		k.hz = hz
		k.past.clear()
		k.last = 0
	}
	if k.hz == 0 {
		return
	}
	k.round = math.Pow(0.001, 1/(max(k.hz, stringsLowest)*max(b.now[StringsRing], 0.05)))
	k.damping = 0.5 * (1 - b.now[StringsTone])
	// The damping is that many samples late itself.
	k.late = b.rate/max(k.hz, stringsLowest) - k.damping
	k.in = 0.8 * math.Sqrt(1-k.round*k.round)
}

func (k *resonator) next(x float64) float64 {
	y := k.past.read(k.late)
	round := y + k.damping*(k.last-y)
	k.last = y
	k.past.put(k.in*x + k.round*round)
	return y
}
