package rackhost

import (
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// oscilloscopeRack is a rack on the Oscilloscope with INPUT at input, its controls added
// while the catalog is from before them.
func oscilloscopeRack(t *testing.T, input int) *Rack {
	t.Helper()
	r := newRack(t)
	insideControls(r)
	magnetControls(r)
	for _, k := range attractor.ModelOf(attractor.OscilloscopeModel).Knobs {
		if _, ok := r.byID[k.ID]; !ok {
			r.byID[k.ID] = len(r.ctls)
			r.ctls = append(r.ctls, racktui.Control{
				ControlInfo: controlspec.ControlInfo{ID: k.ID, Min: float64(k.Min), Max: float64(k.Max), Step: float64(k.Step)},
				Value:       strconv.FormatFloat(float64(k.Def), 'f', -1, 32),
			})
		}
	}
	at := &r.ctls[r.byID[r.selector]]
	if !slices.Contains(at.Options, attractor.OscilloscopeModel) {
		at.Options = append(slices.Clone(at.Options), attractor.OscilloscopeModel)
	}
	at.Value = attractor.OscilloscopeModel
	set(t, r, attractor.OscilloscopeInput, strconv.Itoa(input))
	return r
}

// tubeLit is how many places of the picture are lit.
func tubeLit(p *rackpic.Image, over byte) (n int) {
	for i := 0; i < len(p.Px); i += 3 {
		if max(p.Px[i], p.Px[i+1], p.Px[i+2]) > over {
			n++
		}
	}
	return n
}

func TestTheOscilloscopeDrawsThePictureInOnePhosphor(t *testing.T) {
	r := oscilloscopeRack(t, attractor.OscilloscopeVideo)
	set(t, r, "oscilloscope-graticule", "0")
	for i, p := range linedraw.Phosphors[1:] {
		set(t, r, "oscilloscope-phosphor", strconv.Itoa(i))
		r.scene.crt = crtState{} // no afterglow of the one before
		m := scenePicture(t, r, 320, 240)
		n := tubeLit(m, 60)
		if n < 5000 {
			t.Fatalf("%s: %d places are lit", p.Name, n)
		}
		for j := 0; j < len(m.Px); j += 3 {
			lit := float64(max(m.Px[j], m.Px[j+1], m.Px[j+2])) / 255 / max(p.TR, p.TG, p.TB)
			if lit < 0.4 {
				continue
			}
			for c, of := range []float64{p.TR, p.TG, p.TB} {
				if m.Px[j+c] > sceneBack.B && math.Abs(float64(m.Px[j+c])/255-lit*of) > 0.02 {
					t.Fatalf("%s: a place is %v", p.Name, m.Px[j:j+3])
				}
			}
		}
	}
	if got := r.analyzers.oscilloscope.says; got != attractor.OscilloscopeSaysTest {
		t.Errorf("with no picture it says %q", got)
	}
}

func TestTheOscilloscopeDrawsAModelsLine(t *testing.T) {
	for model, want := range map[string]string{
		"globe": attractor.OscilloscopeSaysLine, "lorenz": attractor.OscilloscopeSaysLine, "clifford": attractor.OscilloscopeSaysLine,
		"mandelbulb": attractor.OscilloscopeSaysNoLine,
	} {
		r := oscilloscopeRack(t, attractor.OscilloscopeInside)
		set(t, r, "oscilloscope-graticule", "0")
		scenePicture(t, r, 320, 240)
		if got := r.analyzers.oscilloscope.says; got != attractor.OscilloscopeSaysNoModel {
			t.Errorf("with no model inside it says %q", got)
		}
		set(t, r, attractor.InsideModel, model)
		for range 3 {
			scenePicture(t, r, 320, 240)
		}
		if got := r.analyzers.oscilloscope.says; got != want {
			t.Errorf("%s: it says %q, want %q", model, got, want)
		}
		if n := tubeLit(scenePicture(t, r, 320, 240), 40); n < 200 {
			t.Errorf("%s: %d places are lit", model, n)
		}
	}
}

// The magnet moves the beam once, and leaves its color alone.
func TestTheMagnetBendsTheOscilloscopesRaster(t *testing.T) {
	r := oscilloscopeRack(t, attractor.OscilloscopeInside)
	set(t, r, "oscilloscope-graticule", "0", attractor.InsideModel, "nestedcube")
	middle := func() (y float64) {
		for range 3 {
			scenePicture(t, r, 320, 240)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		tube := attractor.OscilloscopeTube(r.number, r.pictureSettings())
		landed := r.analyzers.oscilloscope.beam.Land(&tube, r.analyzers.oscilloscope.signal)
		n := 0.0
		for _, p := range landed {
			if p.Light > 0 && p.X > 0.1 {
				y, n = y+float64(p.Y), n+1
			}
		}
		return y / max(n, 1)
	}
	was := middle()
	set(t, r, attractor.MagnetStrength, "60")
	if now := middle(); now > was-0.01 {
		t.Errorf("right of a north pole the model is at %v, and was at %v", now, was)
	}
	set(t, r, attractor.OscilloscopeInput, "0")
	scenePicture(t, r, 320, 240)
	r.mu.Lock()
	defer r.mu.Unlock()
	straight, bent := r.camStraight(), r.camFrame()
	if straight == bent || straight == nil || slices.Equal(straight.Pix, bent.Pix) {
		t.Error("the raster is of the picture that is bent already")
	}
}

// Its sound is the XY Scope's, on knobs of its own.
func TestTheOscilloscopesSoundIsTheXYScopes(t *testing.T) {
	r, _ := toneRack(t, "xy")
	xy, _, _ := r.audioFigure("xy")
	o := oscilloscopeRack(t, attractor.OscilloscopeSound)
	o.sound = r.sound
	o.mu.Lock()
	defer o.mu.Unlock()
	o.oscilloscopeAim()
	got := o.analyzers.oscilloscope.signal
	if len(got) != len(xy.Points) || len(got) < 100 {
		t.Fatalf("%d places, and the XY Scope has %d", len(got), len(xy.Points))
	}
	for i, p := range got {
		if math.Abs(float64(p.X)-xy.Points[i][0]) > 1e-6 || math.Abs(float64(p.Y)-xy.Points[i][1]) > 1e-6 || p.Light != 1 {
			t.Fatalf("place %d is %v, and the XY Scope's %v", i, p, xy.Points[i])
		}
	}
}

func TestTheOscilloscopeGoesOutOfFocusEvenly(t *testing.T) {
	r := oscilloscopeRack(t, attractor.OscilloscopeInside)
	set(t, r, "oscilloscope-graticule", "0", attractor.InsideModel, "nestedcube")
	lit := func(focus string) int {
		set(t, r, "oscilloscope-focus", focus)
		for range 3 {
			scenePicture(t, r, 640, 480)
		}
		r.scene.crt = crtState{}
		n := tubeLit(scenePicture(t, r, 640, 480), 40)
		return n
	}
	best, low, high := lit("0.5"), lit("0"), lit("1")
	if low < 2*best || high < 2*best {
		t.Errorf("%d places are lit in focus, %d with the knob down and %d with it up", best, low, high)
	}
}

func BenchmarkOscilloscopeRaster(b *testing.B) {
	var t testing.T
	r := oscilloscopeRack(&t, attractor.OscilloscopeVideo)
	for b.Loop() {
		if _, err := r.SceneFrame(1280, 800); err != nil {
			b.Fatal(err)
		}
	}
}

// The window draws a glow round a beam by adding it up, which made a picture's raster one
// bright green.
func TestThePictureOnTheOscilloscopeHasNoGlow(t *testing.T) {
	for input, want := range map[int]bool{attractor.OscilloscopeVideo: false, attractor.OscilloscopeSound: true} {
		r := oscilloscopeRack(t, input)
		f, err := r.SceneFrame(640, 480)
		if err != nil {
			t.Fatal(err)
		}
		if got := f.Cells[0].Lines.Halo; got != want {
			t.Errorf("with INPUT at %d the glow is %v", input, got)
		}
	}
}
