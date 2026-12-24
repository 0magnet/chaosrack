package rackhost

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// SLIDE of the Number Tree follows a slow generator on a wave route, and with
// none the tree stands still.
func TestNumberTreeSlideFollowsAnLFO(t *testing.T) {
	r := newRack(t)
	r.SetSpeaker(&fakeSpeaker{r: r})
	set(t, r, r.selector, "padic", "padic-slide", "0.5", "gen-x-wave", "0", "gen-x-out", "1", "gen-x-freq", "-60")
	tops := func() (lo, hi float64) {
		lo, hi = math.Inf(1), math.Inf(-1)
		frame := make([]float32, sampleRate/60)
		for range 120 {
			r.Fill(frame, make([]float32, len(frame)))
			r.mu.Lock()
			r.modulate("padic")
			fig, _ := r.soundFigure("padic")
			r.mu.Unlock()
			top := math.Inf(-1)
			for _, p := range fig.Points {
				top = max(top, p[1])
			}
			lo, hi = min(lo, top), max(hi, top)
		}
		return lo, hi
	}
	if lo, hi := tops(); hi-lo > 1e-6 {
		t.Errorf("with no route the tree's top goes from %v to %v", lo, hi)
	}
	r.mu.Lock()
	r.mod.routes["padic-slide"] = modRoute{channel: "L", level: 0.5, shape: attractor.ModShapeWave}
	r.mu.Unlock()
	if lo, hi := tops(); hi-lo < 0.5 {
		t.Errorf("a generator on SLIDE moves the tree's top only from %v to %v", lo, hi)
	}
}

// A key let go before the next picture is still seen on the Song Sphere, with
// no sound played.
func TestSongSphereShowsATap(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "songsphere")
	picture := func() [][3]float64 {
		r.mu.Lock()
		defer r.mu.Unlock()
		fig, _ := r.soundFigure("songsphere")
		return slices.Clone(fig.Points)
	}
	rest := picture()
	r.KeyPlay("z", true)
	r.KeyPlay("z", false)
	if shown := picture(); len(shown) <= len(rest) {
		t.Errorf("a tap leaves %d points of the %d at rest", len(shown), len(rest))
	}
}

// A link of before to one of the models drawn by the beam names a knob it has
// no more. It loads, in the model's own view.
func TestOldBeamFigureLinkLoads(t *testing.T) {
	r := newRack(t)
	if _, _, _, err := r.LinkLoad("#padic&p.padic-turn=30&p.padic-move=0.7&ar=0", false); err != nil {
		t.Fatal(err)
	}
	if v := r.value("padic-move"); v != "0.7" {
		t.Errorf("padic-move is %q", v)
	}
	if !r.opening.on() {
		t.Error("the tree is not in its opening view")
	}
}

// A link of before to the Sound Tube shows the solid tube it was made with, one
// made now says which look it has, and the model's name alone opens the coil.
func TestOldSoundTubeLinkIsSolid(t *testing.T) {
	r := newRack(t)
	for link, want := range map[string]string{
		"#soundtube&op=1&yz=tri": "1", "#soundtube&yz=tri&p.look=0": "0", "#soundtube": "0",
	} {
		if _, _, _, err := r.LinkLoad(link, false); err != nil {
			t.Fatal(err)
		}
		if v := r.value("soundtube-look"); v != want {
			t.Errorf("%s opens at LOOK %s, not %s", link, v, want)
		}
	}
}
