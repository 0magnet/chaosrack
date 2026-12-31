package rackhost

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// insideControls gives r the module's controls, and all of its models, while the catalog is
// from before them.
func insideControls(r *Rack) {
	if i, ok := r.byID[attractor.InsideModel]; ok {
		for _, model := range attractor.InsideModels("") {
			if !slices.Contains(r.ctls[i].Options, model) {
				r.ctls[i].Options = append(slices.Clone(r.ctls[i].Options), model)
			}
		}
		return
	}
	band := &r.ctls[r.byID[videoBand]]
	band.Options = append(slices.Clone(band.Options), videodeck.BandModel)
	put := func(c controlspec.ControlInfo, at string, options ...string) {
		c.IsSelect = len(options) > 0
		r.byID[c.ID] = len(r.ctls)
		r.ctls = append(r.ctls, racktui.Control{ControlInfo: c, Value: at, Options: options})
	}
	put(controlspec.ControlInfo{ID: attractor.InsideModel}, attractor.InsideOff, append([]string{attractor.InsideOff}, attractor.InsideModels("")...)...)
	put(controlspec.ControlInfo{ID: attractor.InsideFrame}, "rack", "rack", "picture")
	put(controlspec.ControlInfo{ID: attractor.InsideSize, Min: 10, Max: 400, Step: 1, Def: 100}, "100")
	if _, ok := r.byID[attractor.RuttHeight]; !ok {
		put(controlspec.ControlInfo{ID: attractor.RuttHeight, Max: 2, Step: 1}, "0")
	}
	for _, id := range []string{attractor.InsideX, attractor.InsideY, attractor.InsideZ} {
		put(controlspec.ControlInfo{ID: id, Min: -180, Max: 180, Step: 1}, "0")
	}
}

// insideRack is a rack with model as the Video bay's picture.
func insideRack(t *testing.T, model string, pairs ...string) *Rack {
	t.Helper()
	r := newRack(t)
	insideControls(r)
	set(t, r, append([]string{attractor.InsideModel, model}, pairs...)...)
	return r
}

// insidePicture is what the camera reads after a frame of the rack.
func insidePicture(t *testing.T, r *Rack) []byte {
	t.Helper()
	scenePicture(t, r, 80, 60)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.showVideo()
	if f := r.camFrame(); f != nil {
		return bytes.Clone(f.Pix)
	}
	return nil
}

// A model inside is the camera's picture while its selector, BAND and POWER have it on,
// whichever of them was turned.
func TestAModelInsideIsThePicture(t *testing.T) {
	r := insideRack(t, "globe")
	globe, lit := insidePicture(t, r), 0
	for i := 0; i < len(globe); i += 4 {
		if int(globe[i])+int(globe[i+1])+int(globe[i+2]) > 60 {
			lit++
		}
	}
	if lit < 1000 {
		t.Fatalf("the globe lights %d pixels", lit)
	}
	if r.value(videoBand) != videodeck.BandModel || r.value(videoPower) != "1" || r.value(CameraSwitch) != "1" {
		t.Errorf("BAND is on %q, POWER on %q and CAM on %q", r.value(videoBand), r.value(videoPower), r.value(CameraSwitch))
	}
	set(t, r, videoPower, "0")
	if insidePicture(t, r) != nil || r.value(attractor.InsideModel) != attractor.InsideOff {
		t.Error("POWER does not take it off")
	}
	set(t, r, videoPower, "1")
	if insidePicture(t, r) == nil || r.value(attractor.InsideModel) != "globe" {
		t.Error("POWER does not put it on again")
	}
	set(t, r, videoBand, videodeck.BandTest, videoPower, "0", videoPower, "1")
	insidePicture(t, r)
	if r.value(attractor.InsideModel) != attractor.InsideOff {
		t.Error("a test pattern does not take its place")
	}
}

// The plane turns the model inside with FRAME on picture alone.
func TestTheFrameOfTheModelInside(t *testing.T) {
	for _, frame := range []string{"rack", "picture"} {
		r := insideRack(t, "nestedcube", "mode-select", "video", attractor.InsideFrame, frame)
		before := insidePicture(t, r)
		r.mu.Lock()
		r.viewAngle = [3]float64{0.3, 0.8, 0}
		n := &r.videoIn.inside
		n.last = 0
		after := n.draw(r, 0.05).Pix
		r.mu.Unlock()
		if same := bytes.Equal(before, after); same != (frame == "picture") {
			t.Errorf("on %s a turn of the plane leaves the picture as it was: %v", frame, same)
		}
	}
}

// With HEIGHT on depth the globe's middle stands out farthest.
func TestTheReliefOfTheModelInside(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", "ruttetra")
	set(t, r, attractor.RuttThresh, "0")
	insidePicture(t, r)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ctls[r.byID[attractor.RuttHeight]].Value = "2"
	r.videoIn.inside.draw(r, 0.05)
	fig, _ := r.ruttFigure()
	middle, corner := math.Inf(-1), 0.0
	for _, p := range fig.Points {
		if math.Hypot(p[0], p[1]) < 0.1 {
			middle = max(middle, p[2])
		}
		if p[0] < -1.2 && p[1] > 0.9 {
			corner = max(corner, math.Abs(p[2]))
		}
	}
	if corner > 1e-6 || middle < 0.2 {
		t.Errorf("the ground is at %v and the middle at %v", corner, middle)
	}
}

// Every model that there can be draws something, so none in the list is a dark picture.
func TestEveryModelInsideDraws(t *testing.T) {
	if testing.Short() {
		t.Skip("draws every model")
	}
	r := insideRack(t, "globe")
	for _, key := range attractor.InsideModels("") {
		set(t, r, attractor.InsideModel, key)
		// A trail grows from nothing, so it is given four seconds.
		drawn := 0
		for frame := 0; frame < 80 && drawn < 20; frame++ {
			r.mu.Lock()
			f := r.videoIn.inside.draw(r, 0.05)
			r.mu.Unlock()
			if drawn = 0; f == nil {
				continue
			}
			for i := 0; i < len(f.Pix); i += 4 {
				if max(f.Pix[i], f.Pix[i+1], f.Pix[i+2]) > 60 {
					drawn++
				}
			}
		}
		if drawn < 20 && !attractor.GridModelHears(key) && !attractor.ModelOf(key).Sound {
			t.Errorf("%s lights %d pixels", key, drawn)
		}
	}
}

// One picture at a time: a TV station gives way to a model, and a model to a station.
func TestAModelInsideAndTheTVTakeTurns(t *testing.T) {
	r := insideRack(t, "globe")
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	r.sound.tv.tuning = true
	r.insideStart("lorenz")
	if r.sound.tv.tuning || !r.videoIn.inside.on {
		t.Error("the station stays on under a model")
	}
	r.videoStart(func() {})
	if r.videoIn.inside.on {
		t.Error("the model stays on under a video")
	}
}

// And a shared screen to a model, as a model to it.
func TestAModelInsideAndTheScreenTakeTurns(t *testing.T) {
	r := insideRack(t, "globe")
	r.ScreenSet(&screenMade{views: []ScreenView{{7, "Editor"}}})
	r.mu.Lock()
	r.sound.mu.Lock()
	r.insideStart("lorenz")
	r.sound.mu.Unlock()
	v := &r.videoIn
	if err := r.set(videoBand, videodeck.BandScreen); err != nil {
		t.Fatal(err)
	}
	v.screen.views = []ScreenView{{7, "Editor"}}
	r.screenShare()
	if v.inside.on || !v.screen.on {
		t.Errorf("shared over a model: model %v, screen %v", v.inside.on, v.screen.on)
	}
	r.sound.mu.Lock()
	r.insideStart("lorenz")
	r.sound.mu.Unlock()
	if !v.inside.on || v.screen.on {
		t.Errorf("a model over the screen: model %v, screen %v", v.inside.on, v.screen.on)
	}
	r.mu.Unlock()
}

// The spectrogram inside is dark in silence and has the rack's sound otherwise, at the
// rack's own settings of it, and the Rutt-Etra's lines rise where it is loud.
func TestTheSpectrogramInsideHearsTheRack(t *testing.T) {
	played := func(pairs ...string) (rise float64, lit int, top int) {
		r, c := toneRack(t, "ruttetra")
		insideControls(r)
		r.grid.offline = true // drawn each frame, however slow the machine is
		set(t, r, append([]string{attractor.InsideModel, "spectrogram", attractor.RuttThresh, "0", attractor.RuttLines, "200"}, pairs...)...)
		var picture []byte
		for range 20 {
			looks(t, r, c, 0.1)
			picture = insidePicture(t, r)
		}
		top = attractor.InsideHigh
		for i := 0; i < len(picture); i += 4 {
			if picture[i] > 100 {
				lit++
				top = min(top, i/4/attractor.InsideWide)
			}
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		fig, _ := r.ruttFigure()
		low, high := math.Inf(1), math.Inf(-1)
		for _, p := range fig.Points {
			low, high = min(low, p[2]), max(high, p[2])
		}
		return high - low, lit, top
	}
	rise, lit, top := played()
	if lit < 100 || rise < 0.3 {
		t.Errorf("a tone lights %d pixels and lifts the lines by %.3f", lit, rise)
	}
	if rise, lit, _ := played("gen-x-wave", "off"); lit != 0 || rise > 0.01 {
		t.Errorf("silence lights %d pixels and lifts the lines by %.3f", lit, rise)
	}
	if _, _, notes := played("spect-axis", "1"); notes == top {
		t.Errorf("AXIS on notes leaves the tone at row %d", top)
	}
}

// Display's LINE is how wide the lines of the model inside are where its picture fills
// the view, as it is for a model by itself.
func TestTheLineOfAModelInside(t *testing.T) {
	r := insideRack(t, "lorenz")
	for _, c := range []struct {
		line string
		high int
	}{{"1", 540}, {"1", 1080}, {"3", 1080}, {"10", 720}} {
		wide := c.high * 16 / 9
		set(t, r, "line-width", c.line)
		r.mu.Lock()
		r.videoIn.inside.last = 0 // or its picture is the last one still
		r.mu.Unlock()
		scenePicture(t, r, wide, c.high)
		r.mu.Lock()
		alone, inside := float64(lineWidth(r.look().line, wide)), float64(r.videoIn.inside.thick)*float64(c.high)/attractor.InsideHigh
		r.mu.Unlock()
		if math.Abs(inside-alone) > 0.6 {
			t.Errorf("at %d high LINE %s is %.2f pixels inside and %.0f by itself", c.high, c.line, inside, alone)
		}
	}
}

func BenchmarkAModelInside(b *testing.B) {
	for _, model := range []string{"takens", "lorenz", "globe"} {
		b.Run(model, func(b *testing.B) {
			r := insideRack(&testing.T{}, model)
			r.mu.Lock()
			defer r.mu.Unlock()
			r.videoIn.inside.thick = 1
			for b.Loop() {
				r.videoIn.inside.draw(r, 1./60)
			}
		})
	}
}

// A model that is drawn from the sound opens the capture inside another that is not.
func TestAModelInsideOpensTheCapture(t *testing.T) {
	for model, opens := range map[string]bool{"spectrogram": true, "takens": true, "lorenz": false} {
		f := &fakeCapture{}
		withCapture(t, f)
		r, _ := idleRack(t, "ruttetra")
		insideControls(r)
		set(t, r, attractor.InsideModel, model)
		look(t, r)
		if (f.write != nil) != opens {
			t.Errorf("%s inside: the capture is open: %v, want %v", model, f.write != nil, opens)
		}
	}
}

// MAP colors the flat pictures inside, all of what is on them. The Rutt-Etra has the same
// relief of them on every MAP, and scans them without a picture that nothing else shows.
func TestTheFlatPictureInsideOnEveryMap(t *testing.T) {
	r, c := toneRack(t, "video")
	insideControls(r)
	r.grid.offline = true
	set(t, r, attractor.InsideModel, "spectrogram")
	for range 20 {
		looks(t, r, c, 0.1)
		insidePicture(t, r)
	}
	colored := func(colors, reddest string) {
		set(t, r, "gradient-colors", colors)
		looks(t, r, c, 0.05)
		pix := insidePicture(t, r)
		red, blue := 0, 0
		for i := 0; i < len(pix); i += 4 {
			if int(pix[i]) > int(pix[i+2])+60 {
				red++
			}
			if int(pix[i+2]) > int(pix[i])+60 {
				blue++
			}
		}
		if got := map[bool]string{true: "red", false: "blue"}[red > blue]; red+blue < 200 || got != reddest {
			t.Errorf("on MAP %s %d places are red and %d blue", colors, red, blue)
		}
	}
	colored("5", "red")  // heat
	colored("6", "blue") // blue
	set(t, r, "mode-select", "ruttetra", attractor.RuttThresh, "0")
	for range 8 {
		looks(t, r, c, 0.1)
		scenePicture(t, r, 80, 60)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	n := &r.videoIn.inside
	made, sheet := n.made, r.insideSheet()
	if sheet == nil {
		t.Fatal("the Rutt-Etra does not scan its levels")
	}
	heights := func(colors string) (out []float64) {
		r.ctls[r.byID["gradient-colors"]].Value = colors
		sheet.ColorsSet(n.sheetGradient(r))
		fig, _ := r.ruttFigure()
		for _, p := range fig.Points {
			out = append(out, p[2])
		}
		if len(fig.Colors) != len(fig.Points) {
			t.Errorf("%d points have %d colors", len(fig.Points), len(fig.Colors))
		}
		return out
	}
	heat := heights("5")
	if slices.Max(heat)-slices.Min(heat) < 0.3 || !slices.Equal(heat, heights("10")) || !slices.Equal(heat, heights("4")) {
		t.Error("the relief is flat, or another on another MAP")
	}
	changes := sheet.Changes()
	r.mu.Unlock()
	looks(t, r, c, 0.2)
	scenePicture(t, r, 80, 60)
	r.mu.Lock()
	if n.made != made || sheet.Changes() == changes {
		t.Errorf("%d pictures were drawn that nothing shows, and the levels went on: %v", n.made-made, sheet.Changes() != changes)
	}
}

// CYCLE of a Turtle inside turns that Turtle's MOD, past a turn of the knob too, and
// leaves the rack's own Turtle alone.
func TestTheCycleOfATurtleInside(t *testing.T) {
	r := insideRack(t, "turtle", "inside-turtle-mod", "300", "inside-turtle-cycle", "1")
	c := clocked(r)
	watch(t, r, c, 1.5)
	if in, own := r.number("inside-turtle-mod"), r.value("turtle-mod"); in != 301 || own != "25" {
		t.Errorf("after a second and a half the Turtle inside is at %v and the rack's at %v", in, own)
	}
	set(t, r, "pause-sw", "1")
	watch(t, r, c, 2.5)
	if in := r.number("inside-turtle-mod"); in != 301 {
		t.Errorf("paused, it went on to %v", in)
	}
}

// VIEW of a Turtle inside looks down that Turtle's axis.
func TestTheViewOfATurtleInside(t *testing.T) {
	r := insideRack(t, "turtle")
	c := clocked(r)
	watch(t, r, c, 0.5)
	before := insidePicture(t, r)
	r.mu.Lock()
	n := &r.videoIn.inside
	free := n.run.InsidePose(n.knob(r))
	r.mu.Unlock()
	set(t, r, "pause-sw", "1", "inside-turtle-view", "1")
	watch(t, r, c, 0.5)
	r.mu.Lock()
	end := n.run.InsidePose(n.knob(r))
	r.mu.Unlock()
	if free != nil || end == nil {
		t.Fatalf("free has the pose %v and end %v", free, end)
	}
	if bytes.Equal(before, insidePicture(t, r)) {
		t.Error("the picture is the same end-on")
	}
}

// clocked gives r a clock of its own, to be moved on by watch.
func clocked(r *Rack) *clock {
	c := &clock{t: time.Unix(1000, 0)}
	r.sound.now = c.now
	r.sound.games.now = c.now
	return c
}

// GLOW of an XY Scope inside keeps the light of a tone that has stopped, and GRID of a
// Stereo Embedding has its lines behind it.
func TestTheGlowAndTheGridInside(t *testing.T) {
	light := func(model string, after []string, pairs ...string) (sum int) {
		r, c := toneRack(t, "ruttetra")
		insideControls(r)
		r.grid.offline = true // drawn each frame, however slow the machine is
		set(t, r, append([]string{attractor.InsideModel, model}, pairs...)...)
		var picture []byte
		frames := func(n int) {
			for range n {
				looks(t, r, c, 0.05)
				picture = insidePicture(t, r)
			}
		}
		frames(20)
		set(t, r, after...)
		frames(6)
		for i, v := range picture {
			if i%4 != 3 {
				sum += int(v)
			}
		}
		return sum
	}
	stops := []string{"gen-x-wave", "off"}
	if with, without := light("xy", stops, "inside-xy-persist", "0.98"), light("xy", stops); with < 2*without+1000 {
		t.Errorf("a tone just stopped has %d of light with GLOW and %d without", with, without)
	}
	if with, without := light("stereo", nil, "inside-stereo-grat", "2"), light("stereo", nil); with < without+without/20+1000 {
		t.Errorf("the embedding has %d of light with GRID and %d without", with, without)
	}
}
