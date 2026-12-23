package dynamics

import "testing"

// BenchmarkSwarm is what a frame of a swarm costs a particle and step: running
// free, being caught by HOLD, and caught.
func BenchmarkSwarm(b *testing.B) {
	const n = 20000
	k := steerKnobsOf["lorenz"]
	was := k.hold
	defer func() { k.hold = was }()
	run := func(b *testing.B, hold float32, before int) {
		k.hold = 0
		dt, f, _ := FlowFor("lorenz")
		var s Swarm
		s.Ensure("lorenz", n, dt, f, [3]float64{1, 1, 1})
		s.Step(f, dt, 1500, false)
		k.hold = hold
		held, ok := FlowHeld("lorenz")
		if hold > 0 && !ok {
			b.Fatal("not held")
		}
		if ok && before > 0 {
			s.StepHeld(held, dt, before)
		}
		b.ResetTimer()
		steps := 0
		for b.Loop() {
			if ok {
				s.StepHeld(held, dt, 4)
			} else {
				s.Step(f, dt, 4, false)
			}
			steps += 4 * n
		}
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(steps), "ns/step")
	}
	b.Run("free", func(b *testing.B) { run(b, 0, 0) })
	b.Run("catching", func(b *testing.B) { run(b, 1, 20) })
	b.Run("held", func(b *testing.B) { run(b, 1, 8000) })
}

// A swarm HOLD is still catching takes fewer steps a frame, and all of them
// again once its particles are on the loop.
func TestAHeldSwarmTakesFewerStepsWhileItIsCaught(t *testing.T) {
	k := steerKnobsOf["lorenz"]
	was := k.hold
	defer func() { k.hold = was }()
	k.hold = 1
	dt, f, _ := FlowFor("lorenz")
	var s Swarm
	const n = 1000
	s.Ensure("lorenz", n, dt, f, [3]float64{1, 1, 1})
	held, ok := FlowHeld("lorenz")
	if !ok {
		t.Fatal("not held")
	}
	if got := s.HeldSteps(4); got != 4 {
		t.Errorf("%d steps a frame for a small swarm, not 4", got)
	}
	s.StepHeld(held, dt, 6000)
	if got := s.HeldSteps(4); got != 4 || s.loose > n/10 {
		t.Errorf("%d steps a frame with %d of %d loose, not 4", got, s.loose, n)
	}
	if s.loose = 200_000; s.HeldSteps(4) != 1 {
		t.Error("a large swarm being caught takes more than one step a frame")
	}
	if s = (Swarm{}); s.HeldSteps(4) != 4 {
		t.Error("an empty swarm takes no steps")
	}
}
