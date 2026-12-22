package dynamics

import (
	"math"
	"sync"
	"testing"
)

// The typed systems are published while the speaker and the scene look them
// up; an unguarded map there ended the whole process.
func TestTypedSystemsArePublishedWhileTheyAreRead(t *testing.T) {
	defer Unregister4(CustomKey)
	defer ClearCustomMap()
	done := make(chan struct{})
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				FlowFor4(CustomKey)
				HasFlow(CustomKey)
				MapFor(CustomKey)
				Keys()
			}
		})
	}
	field := func(x, y, z, w float64) (float64, float64, float64, float64) { return -x, -y, -z, -w }
	for range 20000 {
		RegisterFlow4(CustomKey, FlowSys4{Dt: func() float64 { return 0.01 }, F: field})
		SetCustomMap(func() MapStep {
			return func(x, y, z float64) (float64, float64, float64) { return x, y, z }
		})
		Unregister4(CustomKey)
		ClearCustomMap()
	}
	close(done)
	readers.Wait()
	if !Registered4("hyperrossler") {
		t.Error("publishing a typed system lost a built-in one")
	}
}

// A field that reads time is stepped at the trajectory's own: x' = 2t gives
// x = t² to the end of the run.
func TestATrajectoryKeepsItsOwnTime(t *testing.T) {
	defer Unregister4(CustomKey)
	defer SetIntegrator(RK4Integrator)
	RegisterFlow4(CustomKey, FlowSys4{
		Dt: func() float64 { return 0.001 },
		F:  func(_, _, _, _ float64) (float64, float64, float64, float64) { return 0, 0, 0, 0 },
		FT: func(_, _, _, _, at float64) (float64, float64, float64, float64) { return 2 * at, 0, 0, 0 },
	})
	for _, in := range []Integrator{RK4Integrator, EulerIntegrator} {
		SetIntegrator(in)
		p := Trajectory(CustomKey, TrajectoryOptions{Transient: 1, Duration: 2, MaxPoints: 5000})
		if len(p) == 0 {
			t.Fatal("no trajectory")
		}
		if got := p[len(p)-1][0] - float64(InitCondFor(CustomKey)[0]); math.Abs(got-9) > 0.02 {
			t.Errorf("integrator %v: x' = 2t is at %.3f after 3 units, want 9", in, got)
		}
	}
}
