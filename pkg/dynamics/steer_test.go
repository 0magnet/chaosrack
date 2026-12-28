package dynamics

import (
	"math"
	"strings"
	"testing"
)

// holdSet turns the Lorenz's HOLD for one test, on its first loop.
func holdSet(t *testing.T, hold float32) {
	t.Helper()
	k := steerKnobsOf["lorenz"]
	was := *k
	k.hold, k.loop = hold, 1
	t.Cleanup(func() { *k = was })
}

// Every flow either has loops to hold or says why not.
func TestEveryFlowHoldsOrSaysWhyNot(t *testing.T) {
	for _, mode := range Keys() {
		if mode == CustomKey {
			continue
		}
		if (HoldLoops(mode) > 0) == (HoldRefusal(mode) != "") {
			t.Errorf("%s: %d loops, refusal %q", mode, HoldLoops(mode), HoldRefusal(mode))
		}
		if _, ok := ParamByID(mode + HoldSuffix); !ok {
			t.Errorf("%s has no HOLD", mode)
		}
	}
	if err := SetParam("sprott"+HoldSuffix, 0.5); err == nil {
		t.Error("a flow that cannot be held took a HOLD")
	}
}

// With HOLD at 0 the steered flow is the flow, bit for bit, under both
// integrators and whatever LOOP says.
func TestHoldOffChangesNothing(t *testing.T) {
	t.Cleanup(func() { SetIntegrator(RK4Integrator) })
	for _, euler := range []Integrator{RK4Integrator, EulerIntegrator} {
		SetIntegrator(euler)
		for mode, k := range steerKnobsOf {
			was := *k
			k.loop = 2
			free, _ := FlowFor4(mode)
			sys, ok := FlowSteered4(mode, nil)
			_, held := FlowHeld(mode)
			if !ok || sys.Steer != nil || held || sys.Euler != free.Euler {
				t.Errorf("%s: held with HOLD at 0", mode)
			}
			ic := InitCondFor(mode)
			a := [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), free.W0}
			b := a
			for range 500 {
				a, b = free.StepAt(a, 0, free.Dt()), sys.StepAt(b, 0, sys.Dt())
			}
			gone := math.IsNaN(a[0]) && math.IsNaN(b[0]) // forward Euler throws some off
			if a != b && !gone {
				t.Errorf("%s: %v held off, %v free", mode, b, a)
			}
			*k = was
		}
	}
}

// Every loop of every flow catches it from different places, repeats, asks for
// next to nothing once it has, and lets go. The limits are holdTrial's.
func TestEveryLoopHolds(t *testing.T) {
	for mode, s := range loopSeeds {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f, h, ic, settle := holdSetting(mode)
			loops := s.loops
			if mode != "lorenz" && mode != "rossler" && len(loops) > 2 {
				loops = []loopSeed{loops[0], loops[len(loops)-1]} // the rest in TestLoopSeeds
			}
			for _, seed := range loops {
				l := loopNear(f, s, seed, seed.at, seed.period)
				if l == nil {
					t.Fatalf("the loop of %d turns is not where the table has it", seed.turns)
				}
				starts := holdStarts(f, h, ic, settle, l.Period/float64(l.Turns), 2)
				if tried := holdTry(f, h, l, 0.5, seed.stiff, starts); !tried.good() {
					t.Errorf("loop of %d turns: %+v", seed.turns, tried)
				}
			}
		})
	}
}

// holdRun runs lorenz as its knobs stand for a time from v, and says how HOLD
// ends up.
func holdRun(r *HoldRun, v [4]float64, time float64) ([4]float64, HoldState, float64) {
	var state HoldState
	var nudge float64
	for t := 0.0; t < time; {
		sys, _ := FlowSteered4("lorenz", r)
		for range 50 {
			v = sys.StepAt(v, t, sys.Dt())
			t += sys.Dt()
		}
		state, nudge = HoldStateAt("lorenz", v)
	}
	return v, state, nudge
}

// A constant turned while the flow is held takes the loop with it; one that
// leaves no loop lets the flow go and says so; turned back, it is held again.
func TestHoldFollowsAConstant(t *testing.T) {
	holdSet(t, 0.6)
	was := LorenzR
	t.Cleanup(func() { LorenzR = was })
	r := &HoldRun{}
	v, state, nudge := holdRun(r, [4]float64{1, 1, 20}, 60)
	if state != HoldHeld || nudge > 1e-3 {
		t.Fatalf("not held to begin with: %v, nudge %g", state, nudge)
	}
	for LorenzR < 34 {
		LorenzR += 0.25
		v, _, _ = holdRun(r, v, 0.2)
	}
	if v, state, nudge = holdRun(r, v, 60); state != HoldHeld || nudge > 1e-3 {
		t.Errorf("ρ at 34: %v, nudge %g", state, nudge)
	}
	LorenzR = 10 // it comes to rest: no loops
	if v, state, _ = holdRun(r, v, 30); state != HoldLost {
		t.Errorf("ρ at 10: %v, want lost", state)
	}
	LorenzR = 28
	if _, state, _ = holdRun(r, v, 60); state != HoldHeld {
		t.Errorf("ρ back at 28: %v, want held", state)
	}
}

// A search made again finds the same loop, to the last bit.
func TestLoopSearchRepeats(t *testing.T) {
	for _, mode := range []string{"lorenz", "rossler"} {
		f, _, ic, _ := holdSetting(mode)
		s := loopSeeds[mode]
		a, b := loopSearched(f, s, s.loops[0], ic), loopSearched(f, s, s.loops[0], ic)
		if a == nil || b == nil || a.Period != b.Period || a.at[0] != b.at[0] {
			t.Errorf("%s: two searches differ", mode)
		}
	}
}

// Each rack has a HOLD of its own.
func TestHoldIsTheRacksOwn(t *testing.T) {
	a, b := NewParamSet(), NewParamSet()
	p, _ := ParamByID("lorenz" + HoldSuffix)
	a.ValuesSet(map[*float32]float32{p.Value: 0.5})
	if a.Value(p.Value) != 0.5 || b.Value(p.Value) != 0 || *p.Value != 0 {
		t.Error("a HOLD turned on one rack is turned on another")
	}
}

// A held trace is the loop gone round, which Free leaves alone.
func TestTrajectoryHeld(t *testing.T) {
	size := func(pts [][3]float64) float64 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range pts {
			lo, hi = min(lo, p[2]), max(hi, p[2])
		}
		return hi - lo
	}
	o := DefaultTrajectory()
	o.Transient = 60
	free := Trajectory("lorenz", o)
	holdSet(t, 0.6)
	held := Trajectory("lorenz", o)
	if got, want := size(held), size(free); got > 0.9*want {
		t.Errorf("held, it is %.3g high; free, %.3g", got, want)
	}
	o.Free = true
	if got := Trajectory("lorenz", o); len(got) != len(free) || got[len(got)-1] != free[len(free)-1] {
		t.Error("Free is not the free flow")
	}
}

func TestHoldTexts(t *testing.T) {
	at := [4]float64{1, 1, 20}
	if s, n := HoldTexts("lorenz", at); s != "free" || n != "" {
		t.Errorf("off reads %q %q", s, n)
	}
	if s, _ := HoldTexts("sprott", at); s != "refused" {
		t.Errorf("a flow that cannot be held reads %q", s)
	}
	for _, share := range []float64{0, 1e-9, 1e-4, 0.012, 0.05} {
		if s := holdPercent(share); len(s) > 8 || !strings.HasSuffix(s, "%") {
			t.Errorf("%g reads %q", share, s)
		}
	}
}

// BenchmarkLoop is what finding a loop costs the page: from the table or the
// last constants, and by a search.
func BenchmarkLoop(b *testing.B) {
	f, _, ic, _ := holdSetting("lorenz")
	s := loopSeeds["lorenz"]
	seed := s.loops[0]
	b.Run("near", func(b *testing.B) {
		for b.Loop() {
			at := seed.at
			at[0] += 0.05
			if loopNear(f, s, seed, at, seed.period) == nil {
				b.Fatal("no loop")
			}
		}
	})
	b.Run("search", func(b *testing.B) {
		for b.Loop() {
			if loopSearched(f, s, seed, ic) == nil {
				b.Fatal("no loop")
			}
		}
	})
	b.Run("step", func(b *testing.B) {
		sys, _ := FlowFor4("lorenz")
		sys.Steer, sys.run = newSteer(loopNear(f, s, seed, seed.at, seed.period), 0.5, 0), &HoldRun{}
		v := seed.at
		for b.Loop() {
			v = sys.StepAt(v, 0, 0.01)
		}
	})
}

// No position of the HOLD knob above 0 is too weak to hold.
func TestTheLowestHoldHolds(t *testing.T) {
	holdSet(t, 0.01)
	r := &HoldRun{}
	if _, state, nudge := holdRun(r, [4]float64{1, 1, 20}, 60); state != HoldHeld || nudge > 1e-3 {
		t.Errorf("at 0.01: %v, nudge %g", state, nudge)
	}
	if got := holdStrength(0.01); got < 0.5 {
		t.Errorf("0.01 holds with %g, under what every loop is known to need", got)
	}
}

// A held run is read off its loop once it is on it, at the flow's own pace, and
// one that is moved, or whose constants are, goes back to being caught.
func TestHeldRunRidesItsLoop(t *testing.T) {
	holdSet(t, 0.6)
	was := LorenzR
	t.Cleanup(func() { LorenzR = was })
	step, ok := FlowHeld("lorenz")
	if !ok {
		t.Fatal("not held")
	}
	r := &HoldRun{}
	x, y, z := 1.0, 1.0, 20.0
	run := func(n int, dt float64) {
		for range n {
			x, y, z = step(r, x, y, z, dt, 1)
		}
	}
	run(40000, 0.005)
	if !r.riding {
		t.Fatal("not riding after 200 time units")
	}
	x0, y0, z0 := x, y, z
	const parts = 1000
	run(3*parts, r.loop.Period/parts)
	if d := math.Hypot(math.Hypot(x-x0, y-y0), z-z0); d > 1e-3 {
		t.Errorf("three times round it is %g from where it was", d)
	}
	x += 3
	run(1, 0.005)
	if r.riding {
		t.Error("still riding after it was moved")
	}
	run(40000, 0.005)
	LorenzR = 30
	step, _ = FlowHeld("lorenz")
	run(1, 0.005)
	if r.riding {
		t.Error("still riding the loop of other constants")
	}
	run(40000, 0.005)
	if !r.riding {
		t.Error("not caught by the loop at the new constants")
	}
}
