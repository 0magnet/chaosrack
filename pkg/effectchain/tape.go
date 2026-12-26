package effectchain

import "math"

const (
	tapeLongest     = 2.0   // seconds: TIME at its top
	tapeRestSeconds = 0.012 // how far behind the head stands with nothing done to it
	tapeSwing       = 0.004 // seconds WOBL moves it either way at 1
	tapeJoinSeconds = 0.03  // how long the head takes to go over to another place
	tapeTurnSeconds = 0.12  // how long the tape takes to turn round
	tapeFlutter     = 7.3   // the quick wobble's rate, in slow ones
)

// tape plays the sound off a tape: at a speed that wavers, that runs down to a
// stop and up again, or backwards a piece at a time.
type tape struct {
	l, r         *line
	slow, quick  swing
	wobble       ramp
	speed        float64
	late, before float64 // samples behind, now and where it is leaving
	joining      int
	join         int
	rest         float64
	filled       float64 // how many samples are on the tape
}

func newTape(rate float64) *tape {
	// Backwards the head falls behind by two samples in each.
	size := int((2*tapeLongest+1)*rate) + 8
	return &tape{l: newLine(size), r: newLine(size), join: int(tapeJoinSeconds * rate), rest: tapeRestSeconds * rate}
}

func (t *tape) start(_ *block) {
	t.l.clear()
	t.r.clear()
	t.slow.start(0)
	t.quick.start(0)
	t.wobble.start(0)
	t.speed = 1
	t.late = t.rest
	t.joining = 0
	t.filled = 0
}

func (t *tape) run(b *block) {
	if b.from == 0 {
		t.slow.next(b.now[TapeRate], 0, b.rate)
		t.quick.next(b.now[TapeRate]*tapeFlutter, 0, b.rate)
		t.wobble.next(tapeSwing * b.rate * b.now[TapeWobble] * (0.94*t.slow.now + 0.06*t.quick.now))
	}
	seconds := min(max(b.now[TapeTime], 0.05), tapeLongest)
	to := 1.0
	step := 1 / (tapeTurnSeconds * b.rate)
	if b.now[TapeStop] > 0.5 {
		to = 0
		step = 1 / (seconds * b.rate)
	} else if b.now[TapeBackwards] > 0.5 {
		to = -1
	}
	piece := t.rest + 2*seconds*b.rate
	for i := range b.n {
		t.l.put(b.l[i])
		t.r.put(b.r[i])
		if t.speed < to {
			t.speed = min(to, t.speed+step)
		} else {
			t.speed = max(to, t.speed-step)
		}
		t.filled = min(t.filled+1, float64(len(t.l.past)))
		t.move(to, min(piece, max(t.rest+1, t.filled-t.rest)))
		wobble := t.wobble.at(b.from + i)
		l := t.l.read(t.late + wobble)
		r := t.r.read(t.late + wobble)
		if t.joining > 0 {
			w := smooth(float64(t.joining) / float64(t.join))
			l += w * (t.l.read(t.before+wobble) - l)
			r += w * (t.r.read(t.before+wobble) - r)
		}
		// A head hears nothing of a tape that stands still.
		g := smooth(min(1, 4*math.Abs(t.speed)))
		b.l[i] = g * l
		b.r[i] = g * r
	}
}

// move takes the head a sample on, and to the sound as it comes in once it is a
// piece behind, or behind for no reason.
func (t *tape) move(to, piece float64) {
	t.late += 1 - t.speed
	t.before += 1 - t.speed
	if t.joining > 0 {
		t.joining--
		return
	}
	if t.speed == 0 {
		t.late = t.rest
		return
	}
	if t.late > piece || t.speed == 1 && to == 1 && t.late > t.rest+1 {
		t.before = t.late
		t.late = t.rest
		t.joining = t.join
	}
}
