package attractor

import (
	"math"
	"testing"
)

func TestLinkOpens(t *testing.T) {
	for link, want := range map[string]bool{
		"lorenz":              true,
		"lorenz&":             true,
		"lorenz&op=1&zm=2":    true,
		"lorenz&zm=2":         false, // made before there was an opening view
		"lorenz&zm=2&op=1":    true,
		"lorenz&zm=2&nop=1":   false,
		"lorenz&rot=1,2,3":    false,
		"rossler&p.a=0.3&g=1": false,
	} {
		if got := LinkOpens(link); got != want {
			t.Errorf("LinkOpens(%q) = %v, want %v", link, got, want)
		}
	}
}

// What a model opens in is of a known source and map, and a pose of its own is
// not one that a figure which comes up face-on would lose.
func TestModelOpenings(t *testing.T) {
	for _, key := range CatalogKeys() {
		pose, posed := OpeningPose(key, false)
		if posed && IsFlatScope(key) {
			t.Errorf("%s comes up face-on and has an opening pose %v", key, pose)
		}
		if m := ModelOf(key); m.Needs != "" && !m.Sound {
			t.Errorf("%s says it needs a sound and draws none", key)
		}
	}
	if got := ModelColorsNow("lorenz", false); got != rackColors {
		t.Errorf("a link that says nothing of an opening shows Lorenz in %v, not the rack's own %v", got, rackColors)
	}
}

func TestOpeningFrame(t *testing.T) {
	run := make([][3]float64, 1000)
	for i := range run {
		s, c := math.Sincos(float64(i) / 10)
		run[i] = [3]float64{10 + c, 2 * s, 0}
	}
	run[0] = [3]float64{500, 0, 0}   // where it starts from
	run[800] = [3]float64{0, 300, 0} // an excursion
	f := NewOpeningFrame(run)
	if m := f.Middle(); math.Abs(m[0]-10) > 0.01 || math.Abs(m[1]) > 0.01 {
		t.Errorf("the middle is %v, want 10, 0, 0", m)
	}
	if f.High[1] > 2.01 {
		t.Errorf("an excursion is in the frame: it reaches %v", f.High)
	}
	f.Follow([][3]float64{{10, 3, 0}}, 1)
	if f.High[1] != 3 {
		t.Errorf("the trail reached 3 and the frame %v", f.High[1])
	}
	f.Follow(nil, 60)
	if h := f.High[1]; h >= 3 || h <= 2 {
		t.Errorf("a second after the trail left 3 the frame reaches %v, want between 2 and 3", h)
	}
}

func TestQuietHint(t *testing.T) {
	var q QuietHint
	if got := q.Text("takens", ModelOf("takens").Needs, 0, 30); got != "" {
		t.Errorf("half a second of silence says %q", got)
	}
	if got := q.Text("takens", ModelOf("takens").Needs, 0, 90); got == "" {
		t.Error("two seconds of silence say nothing")
	}
	if got := q.Text("takens", ModelOf("takens").Needs, 0.1, 1); got != "" {
		t.Errorf("with a sound it says %q", got)
	}
	if got := q.Text("lorenz", ModelOf("lorenz").Needs, 0, 900); got != "" {
		t.Errorf("lorenz, which needs no sound, says %q", got)
	}
}
