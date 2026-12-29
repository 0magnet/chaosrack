package attractor

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// gridModelRefusedModels are those a cell cannot have. The manual lists them.
var gridModelRefusedModels = strings.Fields(`custom bifurcation poincare stlfile terminal termanim hostterm desk lattice
	pong bounceball spectrogram recurrence rta xfer shader ruttetra video slowscan
	oscilloscope`)

func gridModelRefuses(model string) bool {
	for _, m := range gridModelRefusedModels {
		if m == model {
			return true
		}
	}
	return false
}

// gridModelTone is a frame of a chord's sound for a cell's model.
func gridModelTone(at int) *GridModelFrame {
	const rate = 48000
	tone := func(from, n int) []float32 {
		out := make([]float32, n)
		for i := range out {
			t := float64(max(from+i, 0)) / rate
			out[i] = float32(0.05*math.Sin(2*math.Pi*220*t) + 0.04*math.Sin(2*math.Pi*331*t+1))
		}
		return out
	}
	n := rate / 60
	from := at * n
	fresh := tone(from, n)
	return &GridModelFrame{
		Seconds: 1.0 / 60, Now: time.Unix(1000, int64(from)*int64(time.Second)/rate), Rate: rate,
		Fresh:   [4][]float32{fresh, fresh, fresh, fresh},
		Window:  func(k int) (l, r []float32) { l = tone(from+n-k, k); return l, l },
		Picture: func() *videoin.Frame { return videoin.TestPicture(0, 160, 120, nil) },
		Held:    []int{60, 64, 67}, Trail: 2000, Steps: 1, Scale: 1, Sweep: -1,
		Rows: [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
	}
}

// Every model stands in a cell, drawn within what it is framed by, or is one of
// those that stand only once.
func TestEveryModelStandsInACellOrOnlyOnce(t *testing.T) {
	for _, m := range modelsByKey {
		if GridModelStands(m.Key) == gridModelRefuses(m.Key) {
			t.Errorf("%s stands in a cell: %v", m.Key, GridModelStands(m.Key))
		}
		if !GridModelStands(m.Key) || GridPathed(m.Key) {
			continue
		}
		g := NewGridModel(m.Key)
		value := func(id string) float64 {
			v, _ := gridModelDefault(m.Key, id)
			if id == "wfall-src" {
				v = 1
			}
			return v
		}
		var fig Figure
		for at := range 200 {
			f := gridModelTone(at)
			if m.Key == "sprottmorph" {
				f.Trail = 20000 // what the rack starts at, to be framed by
			}
			fig = g.Next(f, value)
		}
		fit := g.Fit()
		if len(fig.Points) == 0 || !(fit.Reach > 0) {
			t.Errorf("%s has %d points in a frame of %v", m.Key, len(fig.Points), fit.Reach)
			continue
		}
		far := 0.0
		for _, p := range fig.Points {
			far = max(far, math.Hypot(math.Hypot(p[0]-fit.Mid[0], p[1]-fit.Mid[1]), p[2]-fit.Mid[2]))
		}
		if far > 1.35*fit.Reach || far < 0.1*fit.Reach {
			t.Errorf("%s reaches %.3f in a frame of %.3f", m.Key, far, fit.Reach)
		}
	}
}

// Two cells of one model that hear the same frame draw the same.
func TestTwoCellsHearTheSame(t *testing.T) {
	for _, model := range []string{"harmony", "takens", "quad", "pitchspiral"} {
		a, b := NewGridModel(model), NewGridModel(model)
		value := func(id string) float64 { v, _ := gridModelDefault(model, id); return v }
		var one, two Figure
		for at := range 30 {
			f := gridModelTone(at)
			one = a.Next(f, value)
			two = b.Next(f, value)
		}
		if len(one.Points) != len(two.Points) || one.Points[len(one.Points)/2] != two.Points[len(two.Points)/2] {
			t.Errorf("%s differs from itself in another cell", model)
		}
	}
}

// Paused, a cell's model stands.
func TestACellsModelStandsStillPaused(t *testing.T) {
	for _, model := range []string{"torus", "harmony", "takens", "stereo", "waterfall", "turtle", "lissajou", "graphicartist", "sprottmorph", "pitchspiral"} {
		g := NewGridModel(model)
		value := func(id string) float64 {
			if id == "wfall-src" || id == "torus-roll" {
				return 1
			}
			v, _ := gridModelDefault(model, id)
			return v
		}
		for at := range 40 {
			g.Next(gridModelTone(at), value)
		}
		still := func() [][3]float64 {
			f := gridModelTone(90)
			f.Seconds, f.Fresh = 0, [4][]float32{}
			return append([][3]float64(nil), g.Next(f, value).Points...)
		}
		one, two := still(), still()
		for k := range one {
			if len(one) != len(two) || one[k] != two[k] {
				t.Errorf("%s moves while paused", model)
				break
			}
		}
	}
}

// A cell's own model goes through a link with its knobs, and out of it again
// with Clear.
func TestACellsModelGoesThroughALink(t *testing.T) {
	var c GridCells
	now := ModelColorsNow("lorenz", true)
	c.ModelSet(1, "henon", "lorenz", now, true)
	c.Set(1, "henon-a", 1.2)
	c.ModelSet(2, "harmony", "lorenz", now, true)
	c.ModelSet(3, "pong", "lorenz", now, true)
	// What another model's knob is at for every cell is in no other part.
	shared := func(id string) (float64, bool) { return 0.25, id == "henon-b" }
	text := c.Link("lorenz", 4, shared)
	if !strings.HasPrefix(text, "B:.m:henon,a:1.2,b:0.25") {
		t.Errorf("the link says %q", text)
	}
	var got GridCells
	got.LinkRead("lorenz", text)
	if again := got.Link("lorenz", 4, nil); again != text {
		t.Errorf("read back it says %q, was %q", again, text)
	}
	if got.OwnModel(1) != "henon" || got.OwnModel(3) != "pong" || got.ApartCount("lorenz", 4) != 3 {
		t.Errorf("the cells draw %q %q", got.OwnModel(1), got.OwnModel(3))
	}
	was := got.Copy()
	got.Clear(1, "lorenz")
	if got.OwnModel(1) != "" || was.OwnModel(1) != "henon" || !got.Clearable(-1, "lorenz") {
		t.Error("Clear took more than B's, or not that")
	}
	got.Clear(-1, "lorenz")
	if text := got.Link("lorenz", 4, nil); text != "" {
		t.Errorf("cleared, the link says %q", text)
	}
}

// A cell turned to the rack's own model is one of the others again, in their
// colors, and a color set by hand stays.
func TestACellTurnedToTheSharedModelIsReleased(t *testing.T) {
	var c GridCells
	now := ModelColorsNow("lorenz", true)
	c.ModelSet(0, "harmony", "lorenz", now, true)
	if !c.GridCellColored(0) {
		t.Error("Harmony came without its colors")
	}
	c.ModelSet(0, "lorenz", "lorenz", now, true)
	if c.OwnModel(0) != "" || c.GridCellColored(0) {
		t.Error("the shared model left the cell its own")
	}
	c.Set(0, "gradient-colors", 8)
	c.ModelSet(0, "harmony", "lorenz", now, true)
	if v, _ := c.Own(0, "gradient-colors"); v != 8 {
		t.Errorf("the map set by hand is %v", v)
	}
}

// The label names the models when they differ, and says of one that stands only
// once where it does.
func TestALabelNamesTheCellsModel(t *testing.T) {
	var c GridCells
	s := GridSweep{Model: "lorenz"}
	if got := c.Label(s, 0, 4, 2); got != "" {
		t.Errorf("alike, a cell says %q", got)
	}
	c.ModelSet(1, "rossler", "lorenz", ModelColorsNow("lorenz", true), true)
	c.Set(1, "rossler-c", 9)
	c.ModelSet(2, "pong", "lorenz", ModelColorsNow("lorenz", true), true)
	for i, want := range []string{GridModelLabel("lorenz"), GridModelLabel("rossler") + " · c 9", GridModelLabel("pong") + " " + gridModelRefused} {
		if got := c.Label(s, i, 4, 2); got != want {
			t.Errorf("cell %d says %q, want %q", i, got, want)
		}
	}
}

// A map that wanders off for ever is held to its cell.
func TestAWanderingMapStrays(t *testing.T) {
	box := GridPathBoxOf("hopalong")
	if box.Strayed(box.Mid) || !box.Strayed([3]float64{box.Mid[0] + 2*box.Far}) {
		t.Errorf("the box of %v holds the wrong points", box.Far)
	}
	if (&GridPathBox{}).Strayed([3]float64{1e9}) {
		t.Error("no box holds a point")
	}
}
