package dynamics

import (
	"runtime"
	"slices"
	"testing"
	"time"
)

// A set's values are in the variables while it is used, and what was there
// is back after it.
func TestParamSetUse(t *testing.T) {
	defer ResetParams()
	s := NewParamSet()
	s.ValuesSet(map[*float32]float32{&LorenzR: 55, &ChenA: 40})
	s.IntegratorSet(EulerIntegrator)
	if LorenzR != 28 || UsingEuler() {
		t.Fatalf("setting a set's values moved the variables: rho %v, euler %v", LorenzR, UsingEuler())
	}
	s.Use(func() {
		if LorenzR != 55 || ChenA != 40 || !UsingEuler() {
			t.Errorf("in use: rho %v, a %v, euler %v", LorenzR, ChenA, UsingEuler())
		}
		LorenzB = 3
		RegisterFlow4(CustomKey, FlowSys4{Dt: func() float64 { return 1 }})
	})
	if LorenzR != 28 || LorenzB == 3 || UsingEuler() || HasFlow(CustomKey) {
		t.Errorf("after: rho %v, beta %v, euler %v, custom %v", LorenzR, LorenzB, UsingEuler(), HasFlow(CustomKey))
	}
	if s.Value(&LorenzB) != 3 || s.Integrator() != EulerIntegrator {
		t.Error("the set did not keep what was written while it was used")
	}
	s.Use(func() {
		if !HasFlow(CustomKey) {
			t.Error("the set did not keep its typed flow")
		}
	})
}

// A long piece of one set's work lets another in between its steps, and goes
// on with its own values.
func TestParamSetYieldLetsAnotherIn(t *testing.T) {
	long, short := NewParamSet(), NewParamSet()
	long.ValuesSet(map[*float32]float32{&LorenzR: 55})
	began, in := make(chan struct{}), make(chan float32, 1)
	go func() {
		<-began
		short.Use(func() { in <- LorenzR })
	}()
	long.Use(func() {
		close(began)
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
			runtime.Gosched() // js has one thread, which the other has to get to wait
			long.Yield()
			if LorenzR != 55 {
				t.Fatal("another set's values after a yield:", LorenzR)
			}
			select {
			case rho := <-in:
				if rho != 28 {
					t.Errorf("the other set ran at rho %v", rho)
				}
				return
			default:
			}
		}
		t.Error("the other set was never let in")
	})
}

// A trajectory gives way as it runs, and comes out the same.
func TestTrajectoryPauses(t *testing.T) {
	o := TrajectoryOptions{Transient: 10, Duration: 50, MaxPoints: 500}
	want := Trajectory("lorenz", o)
	pauses := 0
	o.Pause = func() { pauses++ }
	got := Trajectory("lorenz", o)
	if pauses < 40 {
		t.Errorf("12000 steps paused %d times", pauses)
	}
	if !slices.Equal(want, got) {
		t.Error("a paused trajectory differs")
	}
}
