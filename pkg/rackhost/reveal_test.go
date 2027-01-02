package rackhost

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// revealControls gives r the module's controls while the catalog is from before them, and
// a clock that step moves on.
func revealControls(r *Rack) (step func(seconds float64)) {
	for id, def := range map[string]string{
		attractor.RevealEffect: "off", attractor.RevealFrom: "video", attractor.RevealTo: "next",
		attractor.RevealAmount: "50", attractor.RevealWidth: "0", attractor.RevealTime: "3",
	} {
		if _, ok := r.byID[id]; ok {
			continue
		}
		d := attractor.ModuleControl(id)
		c := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Max: d.Max, Step: d.Step, IsSelect: d.IsSelect}, Value: def}
		for _, o := range d.Options {
			c.Options = append(c.Options, o.Value)
		}
		r.byID[id] = len(r.ctls)
		r.ctls = append(r.ctls, c)
	}
	switchGiven(r, attractor.RevealStart)
	at := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sound.now = func() time.Time { return at }
	return func(seconds float64) { at = at.Add(time.Duration(seconds * float64(time.Second))) }
}

// revealBench is a model by itself with the color bars on channel 1 and another test
// picture on channel 2.
func revealBench(t *testing.T, model string, pairs ...string) (r *Rack, frame func() *image.RGBA) {
	t.Helper()
	r = newRack(t)
	insideControls(r)
	step := revealControls(r)
	set(t, r, "auto-rotate", "0", "mode-select", model, videoBand, "TEST", videoPower, "1")
	r.mu.Lock()
	r.videoChannels.started = true
	r.videoChannelsFill(attractor.VideoChannelSources{1: "TEST6"})
	r.mu.Unlock()
	set(t, r, pairs...)
	return r, func() *image.RGBA {
		step(0.1)
		r.scene.mu.Lock()
		r.scene.angle[1] += 0.04
		r.scene.mu.Unlock()
		m := scenePicture(t, r, 320, 240)
		out := image.NewRGBA(image.Rect(0, 0, m.W, m.H))
		for i := range m.W * m.H {
			out.Pix[4*i], out.Pix[4*i+1], out.Pix[4*i+2], out.Pix[4*i+3] = m.Px[3*i], m.Px[3*i+1], m.Px[3*i+2], 255
		}
		return out
	}
}

// revealPicture keeps m where REVEAL_PICTURES says, to be looked at.
func revealPicture(t *testing.T, name string, m image.Image) {
	t.Helper()
	dir := os.Getenv("REVEAL_PICTURES")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png")) //nolint:gosec // a test's own
	if err == nil {
		err = png.Encode(f, m)
	}
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close() //nolint:errcheck // a picture to look at
}

// revealDiffers is how many pixels of a and b differ by more than a little.
func revealDiffers(a, b []uint8) (n int) {
	for i := 0; i+3 < min(len(a), len(b)); i += 4 {
		for k := range 3 {
			if d := int(a[i+k]) - int(b[i+k]); d > 24 || d < -24 {
				n++
				break
			}
		}
	}
	return n
}

func revealLit(m *image.RGBA) (n int) {
	for i := 0; i < len(m.Pix); i += 4 {
		if max(m.Pix[i], m.Pix[i+1], m.Pix[i+2]) > 60 {
			n++
		}
	}
	return n
}

// Each effect has a picture of its own of the lines, and off has the one it was.
func TestTheRevealOfAModelOnTheScene(t *testing.T) {
	seen := map[string]*image.RGBA{}
	for _, effect := range []string{"off", "films", "depth", "burn", "glass", "brush"} {
		r, frame := revealBench(t, "globe", attractor.RevealEffect, effect, attractor.RevealTime, "1")
		var m *image.RGBA
		for range 8 {
			m = frame()
		}
		revealPicture(t, "native-"+effect, m)
		if n := revealLit(m); n < 200 {
			t.Errorf("%s: %d are lit", effect, n)
		}
		for other, was := range seen {
			if n := revealDiffers(m.Pix, was.Pix); n < 50 {
				t.Errorf("%s and %s differ by %d pixels", effect, other, n)
			}
		}
		seen[effect] = m
		set(t, r, attractor.RevealEffect, "off")
		frame()
		if !r.scene.reveal.Empty() {
			t.Errorf("%s: something is left of it once it is off", effect)
		}
	}
}

// START has the iris go from the one channel to the other, which is then on, and so back.
func TestTheIrisTurnsTheChannel(t *testing.T) {
	r, frame := revealBench(t, "lorenz", attractor.RevealEffect, "iris", attractor.RevealTime, "1", attractor.RevealTo, "2")
	frame()
	first := frame()
	if n := revealDiffers(first.Pix, frame().Pix); n != 0 {
		t.Errorf("%d pixels change before it is started", n)
	}
	set(t, r, attractor.RevealStart, "1")
	for i := range 9 {
		m := frame()
		revealPicture(t, "native-iris-"+strconv.Itoa(i), m)
		if n := revealDiffers(first.Pix, m.Pix); i == 1 && n == 0 {
			t.Error("nothing opens")
		}
	}
	for range 3 {
		frame()
	}
	second := frame()
	if n := revealDiffers(first.Pix, second.Pix); n < 320*240/4 {
		t.Errorf("at the end %d pixels have changed", n)
	}
	r.mu.Lock()
	at, from, to, started := r.videoChannels.at, r.value(attractor.RevealFrom), r.value(attractor.RevealTo), r.value(attractor.RevealStart)
	r.mu.Unlock()
	if at != 1 || from != attractor.RevealVideo || to != "1" || started != "0" {
		t.Errorf("channel %d is on, FROM is at %s, TO at %s and START at %s", at+1, from, to, started)
	}
	set(t, r, attractor.RevealStart, "1")
	for range 13 {
		frame()
	}
	if n := revealDiffers(first.Pix, frame().Pix); n != 0 {
		t.Errorf("back again %d pixels are others", n)
	}
}

// The model inside has them too, on the Video model and by the Cube's six cameras.
func TestTheRevealOfTheModelInside(t *testing.T) {
	for _, faces := range []string{"1", "2"} {
		r := insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, faces)
		step := revealControls(r)
		insidePicture(t, r)
		r.mu.Lock()
		r.videoChannelsFill(attractor.VideoChannelSources{1: "TEST1", 2: "TEST6"})
		r.mu.Unlock()
		drawn := func() []byte {
			step(0.05)
			insidePicture(t, r)
			step(0.05)
			return insideDrawn(r)
		}
		plain := drawn()
		for _, effect := range []string{"films", "depth", "burn", "sound", "glass", "brush"} {
			set(t, r, attractor.RevealEffect, effect)
			m := drawn()
			revealPicture(t, "native-inside-"+faces+"-"+effect, &image.RGBA{Pix: m, Stride: 4 * attractor.InsideWide, Rect: image.Rect(0, 0, attractor.InsideWide, attractor.InsideHigh)})
			if n := revealDiffers(m, plain); n < 1000 {
				t.Errorf("faces %s: with %s %d pixels differ", faces, effect, n)
			}
		}
		set(t, r, attractor.RevealEffect, "iris", attractor.RevealTime, "0.5")
		whole := drawn()
		if n := insideLit(whole); n < len(whole)/4*3/4 {
			t.Errorf("faces %s: the picture of the iris has %d lit", faces, n)
		}
		set(t, r, attractor.RevealStart, "1")
		for range 12 {
			drawn()
		}
		r.mu.Lock()
		from, started := r.value(attractor.RevealFrom), r.value(attractor.RevealStart)
		r.mu.Unlock()
		if from != "3" || started != "0" {
			t.Errorf("faces %s: after the iris FROM is at %s and START at %s", faces, from, started)
		}
		set(t, r, attractor.RevealEffect, "off")
		drawn()
		off := drawn()
		for name, m := range map[string][]byte{"plain": plain, "off": off} {
			revealPicture(t, "native-inside-"+faces+"-"+name, &image.RGBA{Pix: m, Stride: 4 * attractor.InsideWide, Rect: image.Rect(0, 0, attractor.InsideWide, attractor.InsideHigh)})
		}
		if n := revealDiffers(off, plain); n > 100 && faces == "2" { // the cameras turn
			t.Errorf("faces %s: off again %d pixels differ", faces, n)
		}
	}
}

// A scene with nothing behind it has black there.
func TestTheRevealIsOnTheScenesBack(t *testing.T) {
	_, frame := revealBench(t, "globe", attractor.RevealEffect, "films")
	if c := frame().RGBAAt(2, 2); c != (color.RGBA{sceneBack.R, sceneBack.G, sceneBack.B, 255}) {
		t.Errorf("the corner has %v", c)
	}
}

// What the rack plays keeps the lines open, and in silence they are as thin as ever.
func TestTheRevealHearsTheRack(t *testing.T) {
	lit := func(loud bool) int {
		r, frame := revealBench(t, "globe", attractor.RevealEffect, "sound", attractor.RevealTime, "3", attractor.RevealAmount, "100")
		if loud {
			set(t, r, "gen-x-wave", "0", "mix-rl-cl", "0", "mix-rr-cr", "0", "mix-rl-g1", "1", "mix-rr-g1", "1", "gen-x-lvl", "60")
		}
		var m *image.RGBA
		for range 10 {
			m = frame()
		}
		revealPicture(t, "native-sound-"+strconv.FormatBool(loud), m)
		return revealLit(m)
	}
	if quiet, loud := lit(false), lit(true); loud < quiet*3/2 {
		t.Errorf("%d are open in silence and %d with a sound", quiet, loud)
	}
}

// For a GPU the picture is behind, and there are no lines over it.
func TestTheRevealIsRecordedBehind(t *testing.T) {
	r, frame := revealBench(t, "globe", attractor.RevealEffect, "films")
	frame()
	rec := &sceneRecord{frame: &sceneframe.Frame{}}
	if _, err := r.drawScene(320, 240, 1, rec); err != nil {
		t.Fatal(err)
	}
	if rec.backdrop == nil || revealLit(rec.backdrop) < 200 {
		t.Error("the picture is not behind")
	}
	for _, c := range rec.frame.Cells {
		if n := len(c.Lines.Segments) + len(c.Lines.Points) + len(c.Lines.Models); n != 0 {
			t.Errorf("there are %d numbers of lines over it", n)
		}
	}
}
