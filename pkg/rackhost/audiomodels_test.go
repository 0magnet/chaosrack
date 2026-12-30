package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// toneRack is a rack drawing model from generator 1 alone, on both RACK
// rows: the same tone on left and right.
func toneRack(t *testing.T, model string) (*Rack, *clock) {
	t.Helper()
	r, c := idleRack(t, model)
	set(t, r, "gen-x-wave", "0", "mix-rl-cl", "0", "mix-rr-cr", "0", "mix-rl-g1", "1", "mix-rr-g1", "1", "gen-x-lvl", "60")
	looks(t, r, c, 0.3)
	return r, c
}

// spans is how far a figure's points reach on each axis.
func spans(pts [][3]float64) (s [3]float64) {
	for _, p := range pts {
		for a := range 3 {
			s[a] = math.Max(s[a], math.Abs(p[a]))
		}
	}
	return s
}

// The XY's AXES knob turns the scope to mid and side: the same tone on both
// channels is the diagonal on L, R and lies flat along mid.
func TestTheXYsAxesKnobTurnsItToMidAndSide(t *testing.T) {
	r, _ := toneRack(t, "xy")
	fig, _, _ := r.audioFigure("xy")
	for _, p := range fig.Points {
		if math.Abs(p[0]-p[1]) > 1e-6 {
			t.Fatalf("one tone on L and R strays off the diagonal at %v", p)
		}
	}
	set(t, r, "xy-basis", "1")
	fig, _, _ = r.audioFigure("xy")
	if s := spans(fig.Points); s[0] < 0.3 || s[1] > 1e-6 {
		t.Errorf("on mid and side the tone reaches %.3f on mid and %.3f on side; want it all on mid", s[0], s[1])
	}
}

// The smoothing knobs set how many steps the beam takes between samples.
func TestTheSmoothingKnobsSetTheBeamsSteps(t *testing.T) {
	r, _ := toneRack(t, "xy")
	set(t, r, "xy-smooth", "1")
	one, _, _ := r.audioFigure("xy")
	set(t, r, "xy-smooth", "8")
	eight, _, _ := r.audioFigure("xy")
	if len(eight.Points) != 8*len(one.Points) {
		t.Errorf("the XY draws %d points at smoothing 1 and %d at 8", len(one.Points), len(eight.Points))
	}
	set(t, r, r.selector, "takens", "takens-smooth", "1")
	one, _, _ = r.audioFigure("takens")
	set(t, r, "takens-smooth", "16")
	sixteen, _, _ := r.audioFigure("takens")
	if len(sixteen.Points) <= len(one.Points) {
		t.Errorf("Takens draws %d points at smoothing 1 and %d at 16", len(one.Points), len(sixteen.Points))
	}
}

// Takens' SRC knob picks the channel it embeds: the side of a tone on both
// channels is silence.
func TestTakensEmbedsTheChannelItsSourceKnobPicks(t *testing.T) {
	r, _ := toneRack(t, "takens")
	fig, _, _ := r.audioFigure("takens")
	if s := spans(fig.Points); s[0] < 0.3 {
		t.Fatalf("the mix of the tone reaches only %.3f", s[0])
	}
	set(t, r, "takens-chan", "4") // side
	fig, _, _ = r.audioFigure("takens")
	if s := spans(fig.Points); s[0] > 1e-6 {
		t.Errorf("the side of one tone on both channels reaches %.3f", s[0])
	}
}

// Polar's MAP knob bends the vector's length: the unit map puts every point
// on the sphere of radius GAIN.
func TestPolarsMapKnobBendsTheLength(t *testing.T) {
	r, _ := toneRack(t, "polar")
	set(t, r, "polar-map", "3") // unit
	fig, _, _ := r.audioFigure("polar")
	g := r.number("polar-gain")
	for _, p := range fig.Points {
		if n := math.Sqrt(p[0]*p[0] + p[1]*p[1] + p[2]*p[2]); n > 1e-3 && math.Abs(n-g) > 1e-3*g {
			t.Fatalf("the unit map drew a point %.4f from the center; want %v", n, g)
		}
	}
}

// litReach is how far from the middle of a w by h scene the farthest lit
// pixel is, across and down.
func litReach(px []byte, w, h int) (x, y float64) {
	for i := 0; i+2 < len(px); i += 3 {
		if px[i] != sceneBack.R || px[i+1] != sceneBack.G || px[i+2] != sceneBack.B {
			x = math.Max(x, math.Abs(float64((i/3)%w)+0.5-float64(w)/2))
			y = math.Max(y, math.Abs(float64((i/3)/w)+0.5-float64(h)/2))
		}
	}
	return x, y
}

// In a link's own view, with nothing fitted to how loud the sound is, the XY deflects
// a full-scale sample XYScale of half the scene's shorter side, and the polar
// embedding fills the page's camera fit. Natively both once came out about 2.5 times smaller than on the page.
func TestTheAudioModelsFillTheSceneAsThePageDoes(t *testing.T) {
	const w, h = 400, 300
	for _, c := range []struct {
		model string
		at    func(p [3]float64, reach float64) [2]float64 // a point from the middle, in halves of the height
	}{
		{"xy", func(p [3]float64, _ float64) [2]float64 {
			return [2]float64{p[0] * attractor.XYScale, p[1] * attractor.XYScale}
		}},
		{"polar", func(p [3]float64, reach float64) [2]float64 {
			k := 1 / (attractor.ViewTan * (float64(attractor.FitDist(float32(reach), 1)) - p[2]))
			return [2]float64{p[0] * k, p[1] * k}
		}},
	} {
		r, cl := toneRack(t, c.model)
		set(t, r, "auto-rotate", "0", "gen-y-wave", "0", "mix-rr-g1", "0", "mix-rr-g2", "1", "gen-y-lvl", "60")
		r.scene.angle, r.poseTo = [3]float64{}, nil
		r.opening.off = true
		looks(t, r, cl, 0.3)
		fig, _, fit := r.audioFigure(c.model)
		wantX, wantY := 0.0, 0.0
		for _, p := range fig.Points {
			at := c.at(p, reachOf(fit))
			wantX, wantY = max(wantX, math.Abs(at[0])*h/2), max(wantY, math.Abs(at[1])*h/2)
		}
		img, err := r.Scene(w, h, 1)
		if err != nil {
			t.Fatalf("%s: %v", c.model, err)
		}
		x, y := litReach(img.Px, w, h)
		if math.Abs(x-wantX) > 6 || math.Abs(y-wantY) > 6 {
			t.Errorf("%s reaches %.0f by %.0f pixels; the page draws it %.0f by %.0f", c.model, x, y, wantX, wantY)
		}
	}
}

// The XY's beam is the page's one color, whatever the Colors module says.
func TestTheXYBeamIsThePagesColor(t *testing.T) {
	r, _ := toneRack(t, "xy")
	fig, _, _ := r.audioFigure("xy")
	if len(fig.Colors) != len(fig.Points) || len(fig.Colors) == 0 {
		t.Fatalf("the XY colors %d of its %d points", len(fig.Colors), len(fig.Points))
	}
	for _, c := range fig.Colors {
		if c != attractor.XYTraceColor {
			t.Fatalf("the XY beam is %v; the page draws %v", c, attractor.XYTraceColor)
		}
	}
}

// The Stereo Embedding's trigger starts every frame at the tone's rising
// crossing, so the figure stands still; untriggered it starts wherever the
// newest sample left it.
func TestTheStereoTriggerHoldsAToneStill(t *testing.T) {
	first := func(r *Rack, c *clock) (xs []float64) {
		for range 6 {
			looks(t, r, c, 0.05)
			fig, _, _ := r.audioFigure("stereo")
			if len(fig.Points) == 0 {
				t.Fatal("the stereo embedding drew nothing")
			}
			xs = append(xs, fig.Points[0][0])
		}
		return xs
	}
	r, c := toneRack(t, "stereo")
	free := first(r, c)
	moved := false
	for _, x := range free {
		moved = moved || math.Abs(x) > 1
	}
	if !moved {
		t.Errorf("untriggered, every frame began near zero: %.2f", free)
	}
	set(t, r, "stereo-trig", "1")
	for _, x := range first(r, c) {
		// One sample's climb at the crossing, at gain 10.
		if math.Abs(x) > 0.3 {
			t.Errorf("triggered on the rising edge, a frame began at %.2f", x)
		}
	}
}

// SINGLE catches one frame and keeps it, until the run knob moves.
func TestTheStereoSingleShotHoldsItsFrame(t *testing.T) {
	r, c := toneRack(t, "stereo")
	set(t, r, "stereo-trig", "1", "stereo-trun", "2")
	caught, _, _ := r.audioFigure("stereo")
	looks(t, r, c, 0.137)
	held, _, _ := r.audioFigure("stereo")
	if len(held.Points) != len(caught.Points) || held.Points[len(held.Points)/2] != caught.Points[len(caught.Points)/2] {
		t.Error("the single shot did not hold its frame")
	}
	if g, _, _ := r.audioFigure("stereo"); &g.Points[0] != &held.Points[0] {
		t.Error("the single shot drew a new frame")
	}
}

// The GRID knob puts the graticule up, in its gray, behind the trace.
func TestTheStereoGraticule(t *testing.T) {
	r, _ := toneRack(t, "stereo")
	if _, grat, _ := r.audioFigure("stereo"); len(grat.Edges) != 0 {
		t.Fatal("a graticule with the grid off")
	}
	set(t, r, "stereo-grat", "2")
	r.mu.Lock()
	r.frameAnew() // the graticule is at full scale, beyond a view framed to a sound
	r.mu.Unlock()
	_, grat, fit := r.audioFigure("stereo")
	if len(grat.Edges) != 16 || grat.Points[0][0] != fit[0][0] {
		t.Errorf("the full graticule is %d endpoints from %v; want 16 at the gain, %v", len(grat.Edges), grat.Points[0], fit[0])
	}
	img, err := r.Scene(120, 80, 1)
	if err != nil {
		t.Fatal(err)
	}
	gray := 0
	for i := 0; i+2 < len(img.Px); i += 3 {
		if near(img.Px[i:i+3], [3]uint8{56, 66, 82}) {
			gray++
		}
	}
	if gray < 20 {
		t.Errorf("the scene shows %d pixels of graticule", gray)
	}
}

// The XY's GLOW keeps as much of the last frame as the page does at 60
// frames a second, whatever the panel's rate.
func TestTheXYsGlowFadesByTime(t *testing.T) {
	if k := glowKeep(0.9, 1.0/60); math.Abs(k-0.9) > 1e-9 {
		t.Errorf("a 60th of a second keeps %.4f, want 0.9", k)
	}
	if k := glowKeep(0.9, 1.0/30); math.Abs(k-0.81) > 1e-9 {
		t.Errorf("a 30th of a second keeps %.4f, want 0.81", k)
	}
	if glowKeep(0, 1) != 0 || glowKeep(1, 1.0/60) != 0.98 {
		t.Error("GLOW off keeps something, or full keeps more than 0.98")
	}
}

// near reports whether a pixel is within 2 of c on every channel.
func near(p []uint8, c [3]uint8) bool {
	for i := range c {
		if d := int(p[i]) - int(c[i]); d < -2 || d > 2 {
			return false
		}
	}
	return true
}

// Takens is framed to how loud the sound is, as on the page, so a quiet one is
// not a dot.
func TestTakensIsFramedToTheSoundsLevel(t *testing.T) {
	r, _ := toneRack(t, "takens")
	fig, _, _ := r.audioFigure("takens")
	peak := 0.0
	for _, p := range fig.Points {
		peak = max(peak, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
	}
	gain := r.number("takens-gain")
	r.opening.off = true // as a link shows it that says nothing of an opening
	_, _, fit := r.audioFigure("takens")
	want := float64(attractor.TakensFitExtent(attractor.AudioGainFit) * attractor.AudioFitLevel(float32(peak/gain)))
	if got := fit[1][0]; math.Abs(got-want) > 0.01*want {
		t.Errorf("framed to %.2f with a peak of %.3f, the page to %.2f", got, peak/gain, want)
	}
}

// A sound played into a quiet rack is given room once: the camera was fitted to
// the quiet. A link's own view stays there, as it always did.
func TestTakensMakesRoomAfterTheQuiet(t *testing.T) {
	r, c := idleRack(t, "takens")
	set(t, r, "mix-rl-cl", "0", "mix-rr-cr", "0", "mix-rl-g1", "1", "mix-rr-g1", "1", "gen-x-lvl", "60")
	looks(t, r, c, 0.3)
	r.audioFigure("takens")
	set(t, r, "gen-x-wave", "0")
	var fig attractor.Figure
	var fit [][3]float64
	for range 80 {
		looks(t, r, c, 0.05)
		fig, _, fit = r.audioFigure("takens")
	}
	if far := reachOf(fig.Points); fit[1][0]*1.35 < far {
		t.Errorf("framed to %.2f, and the figure reaches %.2f", fit[1][0], far)
	}
	r.opening.off = true
	_, _, fit = r.audioFigure("takens")
	want := float64(attractor.TakensFitExtent(attractor.AudioGainFit) / 16)
	if got := fit[1][0]; math.Abs(got-want) > 0.01*want {
		t.Errorf("framed to %.2f, the page to %.2f", got, want)
	}
}
