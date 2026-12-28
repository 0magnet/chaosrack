package analysis

import (
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A run measures what the plain call does, whatever happens to the constants meanwhile,
// and leaves them as they are.
func TestLyapunovBesideKeepsItsConstants(t *testing.T) {
	want := LyapunovFor("chen")
	var knob *float32
	for _, p := range dynamics.Params("chen") {
		if p.Value != nil {
			knob = p.Value
			break
		}
	}
	was := *knob
	defer func() { *knob = was }()
	run := LyapunovBeside("chen", dynamics.NewParamSet())
	turned := was
	outside := dynamics.NewParamSet()
	for !run.Over() {
		turned += 0.01
		outside.ValuesSet(map[*float32]float32{knob: turned})
		outside.Use(func() {
			if *knob != turned {
				t.Errorf("the constant is %v while another uses it, want %v", *knob, turned)
			}
		})
		time.Sleep(time.Millisecond)
	}
	got, ok := run.Wait()
	if !ok || got != want {
		t.Errorf("measured %+v, %v beside; %+v alone", got, ok, want)
	}
	if turned == was {
		t.Error("the run was over before anything else had a turn")
	}
	if *knob != was {
		t.Errorf("the constant is %v after it, was %v", *knob, was)
	}
}

func TestLyapunovRunStops(t *testing.T) {
	run := LyapunovBeside("hyperqi", dynamics.NewParamSet())
	run.Stop()
	if _, ok := run.Wait(); ok {
		t.Error("a stopped run has a result")
	}
	// Whoever is next has the constants.
	dynamics.NewParamSet().Use(func() {})
}
