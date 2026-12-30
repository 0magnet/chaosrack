package oscilloscope

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

func tubeTest() *Tube {
	return &Tube{Phosphor: linedraw.Phosphors[1], Intensity: 1, Focus: scope.FocusBest, Graticule: 0.5}
}

// halved is a picture that is white in its right half and black in its left.
func halved(w, h int) *videoin.Frame {
	f := &videoin.Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	for i := range w * h {
		if i%w >= w/2 {
			copy(f.Pix[4*i:], []byte{255, 255, 255, 255})
		}
	}
	return f
}

func TestARasterIsAsBrightAsThePictureAndDarkOnItsWayBack(t *testing.T) {
	for _, size := range [][2]int{{8, 6}, {256, 192}, {1920, 1080}, {90, 160}} {
		s := Signal(nil).Raster(halved(size[0], size[1]))
		rows := min(size[1], RasterLines)
		if len(s)%rows != 0 {
			t.Fatalf("%v: %d places in %d lines", size, len(s), rows)
		}
		line := len(s) / rows
		for i, p := range s {
			if math.Abs(float64(p.X)) > HalfWide+1e-6 || math.Abs(float64(p.Y)) > 1+1e-6 {
				t.Fatalf("%v: %v is off the graticule", size, p)
			}
			end := i%line == 0 || i%line == line-1
			if want := !end && p.X > 0; want != (p.Light > 0.99) {
				t.Fatalf("%v: place %d of line %d, %v", size, i%line, i/line, p)
			}
		}
		if s[0].Y <= s[len(s)-1].Y {
			t.Errorf("%v: the first line is not the top", size)
		}
	}
}

func TestTheBeamIsOffBetweenStrokes(t *testing.T) {
	s := Signal(nil).Jump(-1, 0, 1).To(0, 0, 1).Jump(0.5, 0.5, 1).To(0.5, 0.6, 1)
	lit := func(a, b Place) bool { return a.Light > 0 || b.Light > 0 }
	far, away := 0.0, 0.0
	for i := 1; i < len(s); i++ {
		long := math.Hypot(float64(s[i].X-s[i-1].X), float64(s[i].Y-s[i-1].Y))
		if lit(s[i-1], s[i]) {
			far += long
			if long > stepLong+1e-6 {
				t.Errorf("a piece %v long", long)
			}
		} else {
			away += long
		}
	}
	if math.Abs(far-1.1) > 1e-6 || math.Abs(away-math.Hypot(0.5, 0.5)) > 1e-6 {
		t.Errorf("%v lit and %v dark", far, away)
	}
}

func TestASignalLandsWhereItWasAimedWithNoMagnet(t *testing.T) {
	var b Beam
	s := Signal{{0.5, -0.25, 1}, {-1.2, 0.9, 0.5}, {2, 0, 1}, {0, float32(math.NaN()), 1}}
	got := b.Land(tubeTest(), s)
	if got[0] != s[0] || got[1] != s[1] {
		t.Errorf("%v landed as %v", s, got)
	}
	if got[2].Light != 0 || got[3].Light != 0 {
		t.Error("the beam is lit off the glass")
	}
	dim := tubeTest()
	dim.Intensity = 0.5
	if got := b.Land(dim, s); got[0].Light != 0.5 {
		t.Errorf("at half INTENSITY it is %v", got[0].Light)
	}
}

func TestASignalIsKeptWhileTheTubeStandsStill(t *testing.T) {
	var b Beam
	tube, s := tubeTest(), Signal{{0.3, 0, 1}, {0, 0.3, 1}}
	if got := b.Keep(tube, s); got[0] != s[0] {
		t.Errorf("the first landed as %v", got)
	}
	tube.Intensity = 0.5
	if got := b.Keep(tube, s); got[0].Light != 0.5 {
		t.Errorf("after INTENSITY it is %v", got[0].Light)
	}
	settings := videochain.Rest()
	settings.Knobs[videochain.MagnetStrength], settings.Knobs[videochain.MagnetDistance] = 60, 30
	tube.Magnet = settings.Bend(scope.DivX, scope.DivY)
	if got := b.Keep(tube, s); got[0].Y == 0 {
		t.Error("the magnet does not move it")
	}
}

func TestTheMagnetThrowsTheBeam(t *testing.T) {
	settings := videochain.Rest()
	settings.Knobs[videochain.MagnetStrength] = 60
	settings.Knobs[videochain.MagnetDistance] = 30
	tube := tubeTest()
	tube.Magnet = settings.Bend(scope.DivX, scope.DivY)
	var b Beam
	s := Signal{{0.3, 0, 1}, {0, 0.3, 1}}
	got := b.Land(tube, s)
	// A north pole at the middle turns it clockwise.
	if !(got[0].Y < -0.01 && got[1].X > 0.01) {
		t.Errorf("thrown to %v", got)
	}
}

func TestFocusSpreadsTheSpot(t *testing.T) {
	tube := tubeTest()
	if wide, light := tube.Spot(800); wide != 1 || light != 1 {
		t.Errorf("in focus it is %d wide and %v bright", wide, light)
	}
	if got := tube.Passes(800); len(got) != len(linedraw.HaloPasses) {
		t.Errorf("in focus it has %d passes", len(got))
	}
	was, dim := 1, 1.0
	for _, focus := range []float64{0.7, 0.85, 1} {
		tube.Focus = focus
		wide, light := tube.Spot(800)
		if wide <= was || light >= dim {
			t.Errorf("at %v it is %d wide and %v bright", focus, wide, light)
		}
		was, dim = wide, light
		for _, p := range tube.Passes(800) {
			if math.Hypot(float64(p.X), float64(p.Y)) > float64(wide)/2+1 || p.Alpha <= 0 || p.Alpha > float32(light)+1e-6 {
				t.Errorf("at %v a pass is %v", focus, p)
			}
		}
	}
}

func TestTheSpotFillsTheWayBetweenAPicturesLines(t *testing.T) {
	tube := tubeTest()
	tube.Apart = 5.0 / 800
	if wide, light := tube.Spot(800); wide != 4 || light != 1 {
		t.Errorf("with lines 5 pixels apart it is %d wide and %v bright", wide, light)
	}
	for _, p := range tube.Passes(800) {
		if p.X != 0 || math.Abs(float64(p.Y)) > 3 || p.Alpha <= 0 {
			t.Errorf("a pass is %v", p)
		}
	}
	if tube.Focus = 1; len(tube.Passes(800)) != 8*ringsMost+1 {
		t.Errorf("out of focus it has %d passes", len(tube.Passes(800)))
	}
}

func TestTheGraticuleGoesDark(t *testing.T) {
	tube := tubeTest()
	if n := len(tube.Lines()); n != 2*len(scope.Graticule()) {
		t.Errorf("%d places", n)
	}
	tube.Graticule = 0
	if tube.Lines() != nil {
		t.Error("it is lit at 0")
	}
}

func TestTheNumbersAreThePlaces(t *testing.T) {
	got := Signal{{1, 2, 3}, {4, 5, 6}}.Numbers()
	for i, v := range got {
		if v != float32(i+1) {
			t.Fatal(got)
		}
	}
	if len(got) != 6 || Signal(nil).Numbers() != nil {
		t.Error(got)
	}
}

func BenchmarkRasterAndLand(b *testing.B) {
	f := halved(640, 480)
	settings := videochain.Rest()
	settings.Knobs[videochain.MagnetStrength] = 60
	tube := tubeTest()
	tube.Magnet = settings.Bend(scope.DivX, scope.DivY)
	var beam Beam
	var s Signal
	for b.Loop() {
		s = s[:0].Raster(f)
		beam.Land(tube, s)
	}
}
