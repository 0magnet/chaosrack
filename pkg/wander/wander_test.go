package wander

import (
	"math"
	"slices"
	"testing"
)

// TestFlowsStayInRange runs every flow for an hour at one turn a second and at
// ten. None may leave its range.
func TestFlowsStayInRange(t *testing.T) {
	for _, rate := range []float64{1, 10} {
		for i := range Flows {
			f := &Flows[i]
			s := NewSource()
			s.FlowSet(f.Key)
			lost := 0
			p := f.start
			for range StepsPerTurn * int(3600*rate) {
				p = f.step(p, f.turn/StepsPerTurn)
				o := f.output(p)
				for k, v := range o {
					if !(math.Abs(v) <= 1) {
						lost++
						if lost < 4 {
							t.Errorf("%s: output %d is %v", f.Key, k, v)
						}
					}
				}
			}
			if lost > 0 {
				t.Errorf("%s at %v turns a second: %d steps out of range", f.Key, rate, lost)
			}
		}
	}
}

// TestSourceNeverSettles looks at an hour of each output in minutes: each
// minute covers a good part of the range and no two are the same.
func TestSourceNeverSettles(t *testing.T) {
	for i := range Flows {
		s := NewSource()
		s.FlowSet(Flows[i].Key)
		s.RateSet(1)
		var before [3]float64
		for minute := range 60 {
			lo, hi, sum := [3]float64{1, 1, 1}, [3]float64{-1, -1, -1}, [3]float64{}
			for range 60 * 50 {
				s.Advance(1.0 / 50)
				for k, v := range s.Now() {
					lo[k], hi[k] = min(lo[k], v), max(hi[k], v)
					sum[k] += v * v
				}
			}
			for k := range lo {
				if hi[k]-lo[k] < 0.6 {
					t.Errorf("%s: output %d covers only %.2f to %.2f in minute %d", Flows[i].Key, k, lo[k], hi[k], minute)
				}
			}
			if minute > 0 && sum == before {
				t.Errorf("%s: minute %d is the one before again", Flows[i].Key, minute)
			}
			before = sum
		}
	}
}

// path is a source's samples through a list of changes, in chunks of n.
func path(chunk int, change func(second int, s *Source)) []float32 {
	const rate = 48000
	s := NewSource()
	var out []float32
	var buf [3][]float32
	for second := range 12 {
		change(second, s)
		for left := rate; left > 0; {
			n := min(chunk, left)
			s.Render(&buf, n, rate)
			for k := range buf {
				out = append(out, buf[k][n-1])
			}
			left -= n
		}
	}
	return out
}

// TestTheSameStartGivesTheSamePath wants a take repeated to the last bit by a
// second source, and by one restarted.
func TestTheSameStartGivesTheSamePath(t *testing.T) {
	turns := func(second int, s *Source) {
		switch second {
		case 0:
			s.FlowSet("lorenz")
			s.RateSet(3)
		case 4:
			s.LoopSet(2)
		case 8:
			s.LoopSet(0)
		}
	}
	if !slices.Equal(path(480, turns), path(480, turns)) {
		t.Error("two sources went different ways")
	}
	s := NewSource()
	s.RateSet(5)
	take := func() (out [][3]float64) {
		s.Restart()
		s.Advance(2 * jumpSeconds)
		for range 400 {
			s.Advance(0.05)
			out = append(out, s.Now())
		}
		return out
	}
	if a, b := take(), take(); !slices.Equal(a, b) {
		t.Error("a restart went another way")
	}
}

// TestAPathIsPinned holds the arithmetic to the values it gave when it was
// written, which the page's build and every processor's must give too. A
// product joined to a sum shows here within some fifty turns.
func TestAPathIsPinned(t *testing.T) {
	for i, want := range pinned {
		f := &Flows[i]
		p := f.start
		for range 200 * StepsPerTurn {
			p = f.step(p, f.turn/StepsPerTurn)
		}
		if p != want {
			t.Errorf("%s is at %v, was %v", f.Key, p, want)
		}
	}
}

// TestRateDoesNotMoveThePath wants the same places in the same order at
// another rate.
func TestRateDoesNotMoveThePath(t *testing.T) {
	slow, fast := NewSource(), NewSource()
	slow.RateSet(1)
	fast.RateSet(8)
	for range 2000 {
		slow.Advance(1.0 / 32)
		fast.Advance(1.0 / 256)
		if a, b := slow.Now(), fast.Now(); a != b {
			t.Fatalf("%v at one rate and %v at the other", a, b)
		}
	}
}

// TestLoopsClose wants each loop to close on itself and to repeat exactly.
func TestLoopsClose(t *testing.T) {
	for i := range Flows {
		f := &Flows[i]
		for n := 1; n <= Loops; n++ {
			l := f.loops[n-1]
			steps := l.turns * StepsPerTurn
			p := l.at
			for range steps {
				p = f.step(p, l.period/float64(steps))
			}
			a, b := f.output(l.at), f.output(p)
			for k := range a {
				if math.Abs(a[k]-b[k]) > 1e-3 {
					t.Errorf("%s loop %d is open by %v at output %d", f.Key, n, b[k]-a[k], k)
				}
			}
			s := NewSource()
			s.FlowSet(f.Key)
			s.LoopSet(n)
			round := func() (out [][3]float64) {
				for range steps {
					s.forward()
					out = append(out, s.a)
				}
				return out
			}
			if x, y := round(), round(); !slices.Equal(x, y) {
				t.Errorf("%s loop %d is not the same twice", f.Key, n)
			}
		}
	}
}

// TestHoldingAndLettingGoAreSmooth wants no step in the outputs as the flow is
// brought onto a loop, moved to another and let go, the repeat to be strict
// after one turn, and chaos to be back some turns after it is let go.
func TestHoldingAndLettingGoAreSmooth(t *testing.T) {
	const rate = 1000.0
	for i := range Flows {
		s := NewSource()
		s.FlowSet(Flows[i].Key)
		s.RateSet(1)
		was, most, usual := s.Now(), 0.0, 0.0
		run := func(turns float64, most *float64) (out [][3]float64) {
			for range int(turns * rate) {
				s.Advance(1 / rate)
				o := s.Now()
				for k := range o {
					*most = max(*most, math.Abs(o[k]-was[k]))
				}
				was = o
				out = append(out, o)
			}
			return out
		}
		run(40, &usual)
		for _, n := range []int{1, 3, 4, 0, 2} {
			s.LoopSet(n)
			run(1.1, &most)
			if n == 0 {
				continue
			}
			turns := float64(Flows[i].loops[n-1].turns)
			a, b := run(turns, &most), run(turns, &most)
			if d := apart(a, b); d > 1e-6 {
				t.Errorf("%s loop %d: %v apart a round later", Flows[i].Key, n, d)
			}
		}
		if most > 2*usual {
			t.Errorf("%s: a step of %v, and %v while it runs free", Flows[i].Key, most, usual)
		}
		s.LoopSet(0)
		turns := float64(Flows[i].loops[1].turns)
		var free float64
		for range 12 {
			a := run(turns, &most)
			free = max(free, apart(a, run(turns, &most)))
		}
		if free < 0.3 {
			t.Errorf("%s: let go, it still keeps within %v of its loop", Flows[i].Key, free)
		}
	}
}

func apart(a, b [][3]float64) (d float64) {
	for i := range a {
		for k := range a[i] {
			d = max(d, math.Abs(a[i][k]-b[i][k]))
		}
	}
	return d
}

// TestFreezeStandsStill also wants the source to go on from there.
func TestFreezeStandsStill(t *testing.T) {
	s := NewSource()
	s.RateSet(2)
	s.Advance(3)
	at := s.Now()
	s.FreezeSet(true)
	s.Advance(100)
	if s.Now() != at {
		t.Error("it moved while frozen")
	}
	s.FreezeSet(false)
	s.Advance(0.1)
	if s.Now() == at {
		t.Error("it stayed frozen")
	}
}

// TestTheClockAndTheSoundAgree wants what a picture sees to be what was heard,
// whichever of them moved the source.
func TestTheClockAndTheSoundAgree(t *testing.T) {
	heard, seen := NewPlayer(), NewPlayer()
	var buf [3][]float32
	const rate, ahead = 48000, 0.1
	heard.RateSet(1)
	seen.RateSet(1)
	seen.Look(0, 0, false)
	heard.Render(&buf, rate*ahead, rate)
	for frame := range 600 {
		clock := float64(frame) / 60
		a, b := heard.Look(clock, ahead, true), seen.Look(clock, 0, false)
		for k := range a {
			if math.Abs(a[k]-b[k]) > 2e-3 {
				t.Fatalf("at %.2f s one is at %v and the other at %v", clock, a, b)
			}
		}
		heard.Render(&buf, rate/60, rate)
	}
	// The speakers stop: the picture goes on without a jump.
	was := heard.Look(10, ahead, true)
	for frame := range 60 {
		now := heard.Look(10+float64(frame)/60, 0, false)
		for k := range now {
			if math.Abs(now[k]-was[k]) > 0.25 {
				t.Fatalf("a jump from %v to %v", was, now)
			}
		}
		was = now
	}
}

func TestRateKnob(t *testing.T) {
	if r := RateOfKnob(RateKnobLeast); r > 1.0/300 || r < 1.0/400 {
		t.Errorf("the slowest is %v turns a second", r)
	}
	if v := RateKnobOf(RateOfKnob(17)); math.Abs(v-17) > 1e-9 {
		t.Errorf("17 comes back as %v", v)
	}
}

func BenchmarkRenderSlow(b *testing.B) { renderBench(b, 0.2) }
func BenchmarkRenderFast(b *testing.B) { renderBench(b, 400) }

func renderBench(b *testing.B, rate float64) {
	s := NewSource()
	s.RateSet(rate)
	var buf [3][]float32
	for b.Loop() {
		s.Render(&buf, 48000, 48000)
	}
}

// The trail is the path itself, however many steps a frame moves on by.
func TestTheTrailIsOnThePath(t *testing.T) {
	fine, coarse := NewSource(), NewSource()
	for range 4000 {
		fine.Advance(0.5 / StepsPerTurn / fine.rate)
	}
	for range 20 {
		coarse.Advance(100.0 / StepsPerTurn / coarse.rate)
	}
	a, b := fine.Trail(), coarse.Trail()
	if len(a) != len(b) || len(a) < TrailTurn {
		t.Fatalf("trails of %d and %d places", len(a), len(b))
	}
	for i := range len(a) - 1 {
		p, q := a[len(a)-2-i], b[len(b)-2-i]
		if math.Hypot(p[0]-q[0], p[1]-q[1]) > 0.02 {
			t.Fatalf("%d places back the trail is at %v by small steps and at %v by large ones", i, p, q)
		}
	}
}
