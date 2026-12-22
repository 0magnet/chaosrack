package attractor

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/0magnet/chaosrack/pkg/analysis"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// TestACustomFlowCanStepWithRK4: the Custom template, Lorenz, at a step
// forward Euler cannot take. Stepped by Euler it diverges, no attractor at
// all; by RK4, the default, it measures chaotic — which is the system the
// page then draws, and the registry's Euler mark is what tells the readouts
// so.
func TestACustomFlowCanStepWithRK4(t *testing.T) {
	c := NewCustomSystem()
	c.SetDt(0.03)
	c.Compile()
	defer dynamics.Unregister4(dynamics.CustomKey)
	if !c.RK4() {
		t.Fatal("the integrator is not RK4 by default")
	}
	c.SetRK4(false)
	defer dynamics.SetIntegrator(dynamics.RK4Integrator)
	if s, _ := dynamics.FlowFor4(dynamics.CustomKey); !s.Euler {
		t.Fatal("choosing Euler left the Custom flow registered as RK4")
	}
	euler := analysis.LyapunovFor(dynamics.CustomKey)
	c.SetRK4(true)
	if s, _ := dynamics.FlowFor4(dynamics.CustomKey); s.Euler {
		t.Fatal("choosing RK4 left the Custom flow registered as Euler")
	}
	rk4 := analysis.LyapunovFor(dynamics.CustomKey)
	t.Logf("dt 0.03: euler %+v, rk4 %+v", euler, rk4)
	if rk4.Verdict != "chaotic" {
		t.Errorf("Lorenz under RK4 at dt 0.03 measured %q (λ %.3f), want chaotic", rk4.Verdict, rk4.Lambda)
	}
	if euler.Verdict != "diverged" {
		t.Errorf("Lorenz under Euler at dt 0.03 measured %q (λ %.3f), want diverged: the step no longer tells the integrators apart", euler.Verdict, euler.Lambda)
	}
}

// The scene and the speaker step a typed flow at once, on a rack that is not
// one thread: each call answers from its own numbers.
func TestATypedFlowIsSteppedByMoreThanOneCaller(t *testing.T) {
	c := NewCustomSystem()
	c.Compile()
	defer dynamics.Unregister4(dynamics.CustomKey)
	callersAgree(t, func() func(float64) [3]float64 {
		sys, _ := dynamics.FlowFor4(dynamics.CustomKey)
		return func(x float64) [3]float64 {
			dx, dy, dz, _ := sys.F(x, 2, 3, 0)
			return [3]float64{dx, dy, dz}
		}
	})
	c.SetFlavor(true, false, false)
	defer dynamics.ClearCustomMap()
	if !dynamics.IsMap(dynamics.CustomKey) {
		t.Fatal("no typed map")
	}
	callersAgree(t, func() func(float64) [3]float64 {
		m, _ := dynamics.MapFor(dynamics.CustomKey)
		return func(x float64) [3]float64 {
			dx, dy, dz := m.Step(x, 2, 3)
			return [3]float64{dx, dy, dz}
		}
	})
}

// callersAgree looks a system up in several goroutines and steps it there,
// each with its own argument, and compares every answer with the one it gives
// alone.
func callersAgree(t *testing.T, lookup func() func(x float64) [3]float64) {
	t.Helper()
	var wg sync.WaitGroup
	var wrong atomic.Int64
	for g := range 4 {
		x := float64(g + 1)
		want := lookup()(x)
		wg.Go(func() {
			f := lookup()
			for range 200000 {
				if f(x) != want {
					wrong.Add(1)
				}
			}
		})
	}
	wg.Wait()
	if n := wrong.Load(); n > 0 {
		t.Errorf("%d of 800000 answers mixed two callers' numbers", n)
	}
}

// Equations that read t are driven by it: x' = cos(t) − x and y' = sin(t) − y
// settle on a circle, not on a point.
func TestATimeDependentFlowIsDriven(t *testing.T) {
	c := NewCustomSystem()
	c.SetEquation(0, "cos(t) - x")
	c.SetEquation(1, "sin(t) - y")
	c.SetEquation(2, "0")
	c.Compile()
	defer dynamics.Unregister4(dynamics.CustomKey)
	dx, dy, _ := Extent(dynamics.Trajectory(dynamics.CustomKey, dynamics.DefaultTrajectory()))
	if dx < 1.3 || dy < 1.3 {
		t.Errorf("the driven flow spans %.3g x %.3g, want about 1.41 each way", dx, dy)
	}
	var p PoincareSection
	p.Set("sect-axis", 0)
	for range 40 {
		p.Run(dynamics.CustomKey, 1, 1)
	}
	if p.Crossings() < 2 {
		t.Errorf("the section of the driven flow has %d crossings", p.Crossings())
	}
}
