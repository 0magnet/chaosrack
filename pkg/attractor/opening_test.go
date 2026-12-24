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
		if m := ModelOf(key); (m.Needs != "" || m.NeedsRack) && !m.Sound {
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
	was := *f
	for i := range 600 {
		f.Follow([][3]float64{{10, 2.3 * math.Sin(float64(i)/9), 0}}, true) // no orbit is quite like the last
	}
	if f.Low != was.Low || f.High != was.High || len(f.Reached) != len(was.Reached) {
		t.Errorf("the frame moved with the trail, from %v to %v", was.High, f.High)
	}
	f.Follow([][3]float64{{10, 3.5, 0}}, false)
	if f.High != was.High {
		t.Errorf("a figure at rest moved the frame to %v", f.High)
	}
	f.Follow([][3]float64{{10, 3.5, 0}}, true)
	if f.High[1] != 3.5 {
		t.Errorf("the trail reached 3.5 and the frame %v", f.High[1])
	}
	f.Follow([][3]float64{{10, 0, 0}}, true)
	if f.High[1] != 3.5 {
		t.Errorf("the frame closed in to %v", f.High[1])
	}
	g := NewOpeningFrame(nil)
	for _, r := range []float64{1, 4, 2} {
		g.Follow([][3]float64{{-r, 0, 0}, {r, r, 0}}, false)
	}
	if g.High[0] != 4 || g.Low[0] != -4 {
		t.Errorf("a figure that reached 4 has the frame %v to %v", g.Low, g.High)
	}
}

func TestQuietHint(t *testing.T) {
	var q QuietHint
	if got := q.Text("xfer", ModelOf("xfer").Needs, 0, 30); got != "" {
		t.Errorf("half a second of silence says %q", got)
	}
	if got := q.Text("xfer", ModelOf("xfer").Needs, 0, 90); got == "" {
		t.Error("two seconds of silence say nothing")
	}
	if got := q.Text("xfer", ModelOf("xfer").Needs, 0.1, 1); got != "" {
		t.Errorf("with a sound it says %q", got)
	}
	if got := q.Text("lorenz", ModelOf("lorenz").Needs, 0, 900); got != "" {
		t.Errorf("lorenz, which needs no sound, says %q", got)
	}
}
