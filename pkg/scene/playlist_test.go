package scene

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestPlaylistParse(t *testing.T) {
	pl, err := PlaylistParse(" a.wasm, ,b.wasm", "20", "", "wipe:90")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(pl.URLs, "|") != "a.wasm|b.wasm" {
		t.Errorf("URLs %q", pl.URLs)
	}
	if pl.Each != 20 || pl.Crossfade != SetCrossfadeDefault {
		t.Errorf("each %g crossfade %g", pl.Each, pl.Crossfade)
	}
	if pl.Transition.Kind != scenekit.TransitionWipe || pl.Transition.Angle < 1.57 || pl.Transition.Angle > 1.571 {
		t.Errorf("transition %+v", pl.Transition)
	}
	for _, bad := range [][3]string{{"x", "", ""}, {"", "-1", ""}, {"", "", "spin"}, {"", "Inf", ""}} {
		if _, err := PlaylistParse("a.wasm", bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("each %q crossfade %q transition %q: no error", bad[0], bad[1], bad[2])
		}
	}
}

func TestSetTransitionStepMorphDissolves(t *testing.T) {
	s, err := SetTransitionStep(scenekit.Transition{Kind: scenekit.TransitionMorph})
	if err != nil {
		t.Fatal(err)
	}
	if s.Kind != scenekit.TransitionDissolve || s.Seconds != scenekit.TransitionSecondsDefault {
		t.Errorf("step %+v", s)
	}
}

func TestControlParse(t *testing.T) {
	controls := []scenekit.Control{
		{Name: "mood", Type: scenekit.ControlChoice, Options: []string{"calm", "storm"}},
		{Name: "drive", Type: scenekit.ControlSlider, Min: 0, Max: 1},
	}
	for _, c := range []struct {
		spec, name string
		v          float64
		ok         bool
	}{
		{"mood=storm", "mood", 1, true},
		{" drive = 0.25 ", "drive", 0.25, true},
		{"mood=1", "mood", 1, true},
		{"drive", "", 0, false},
		{"mood=gale", "mood", 0, false},
	} {
		name, v, err := ControlParse(controls, c.spec)
		if (err == nil) != c.ok || (c.ok && (name != c.name || v != c.v)) {
			t.Errorf("%q: %q %g %v", c.spec, name, v, err)
		}
	}
}
