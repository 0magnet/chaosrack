package rackhost

import (
	"math"
	"testing"
)

// rounds is how many times a second the model's first output goes round, by its
// upward crossings of zero.
func roundsHeard(r *Rack, n int) (perSecond, peak float64) {
	var out [3][]float32
	r.sound.mu.Lock()
	r.sound.model.render(&out, n)
	r.sound.mu.Unlock()
	up := 0
	for i := 1; i < n; i++ {
		if out[1][i-1] < 0 && out[1][i] >= 0 {
			up++
		}
		peak = max(peak, math.Abs(float64(out[1][i])))
	}
	return float64(up) * sampleRate / float64(n), peak
}

// A solid is played by the beam going round it whether the beam draws or not,
// a curve by its trail, and SPD moves either an octave for 12.
func TestModelOutPlaysSolidsAndCurves(t *testing.T) {
	for _, key := range []string{"nestedcube", "globe", "lissajou"} {
		r := newRack(t)
		set(t, r, r.selector, key, "auto-rotate", "0", "mo-spd", "-24", "mo-lvl", "80")
		scenePicture(t, r, 200, 120)
		low, peak := roundsHeard(r, 4*sampleRate)
		if low <= 0 || peak < 0.1 || peak > 1 {
			t.Fatalf("%s: %v rounds a second, peak %v", key, low, peak)
		}
		set(t, r, "mo-spd", "-12")
		if high, _ := roundsHeard(r, 4*sampleRate); math.Abs(high/low-2) > 0.05 {
			t.Errorf("%s: %v rounds a second at SPD -24 and %v at -12", key, low, high)
		}
	}
}

// With B on, the scene has the stretch the beam covered and the GPU's frame
// changes, C measures it another way, and the readout says how often it goes round.
func TestTheBeamDrawsTheFigure(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "globe", "auto-rotate", "0", "pause-sw", "1", "mo-spd", "-48")
	whole := litPixels(scenePicture(t, r, 200, 120).Px)
	r.mu.Lock()
	model := r.analyzers.ro.hz
	r.mu.Unlock()
	set(t, r, "mo-beam", "1")
	scenePicture(t, r, 200, 120)
	if part := litPixels(scenePicture(t, r, 200, 120).Px); part == 0 || part >= whole {
		t.Errorf("the beam lights %d pixels of the globe's %d", part, whole)
	}
	set(t, r, "mo-cam", "1", "camera-zoom", "-50")
	r.scene.mu.Lock()
	r.scene.beam.hzAt = r.scene.beam.hzAt.Add(-1e9)
	r.scene.mu.Unlock()
	scenePicture(t, r, 200, 120)
	r.mu.Lock()
	camera := r.analyzers.ro.hz
	r.mu.Unlock()
	if model == "--" || camera == "--" || model == camera {
		t.Errorf("the readout says %q in the model's frame and %q in the camera's", model, camera)
	}
}
