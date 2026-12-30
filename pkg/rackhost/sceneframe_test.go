package rackhost

import (
	"image"
	"image/gif"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

func gpuFrame(t *testing.T, r *Rack, w, h int) *sceneframe.Frame {
	t.Helper()
	f, err := r.SceneFrame(w, h)
	if err != nil {
		t.Fatal(err)
	}
	if f.Image != nil {
		t.Fatal("the GPU was given the CPU's picture")
	}
	return f
}

// The Grid's cells are recorded each in its own part of the frame, at the
// frame's full size, as gridFrame lays them out.
func TestSceneFrameRecordsTheGridsCells(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, "torus", "view-n", "2")
	f := gpuFrame(t, r, 320, 200)
	r.mu.Lock()
	want := gridCells(r.gridNow(320, 200), 320, 200)
	r.mu.Unlock()
	if len(want) < 2 || len(f.Cells) != len(want) {
		t.Fatalf("%d cells recorded, want %d", len(f.Cells), len(want))
	}
	for i, c := range f.Cells {
		if c.At != want[i] || c.Lines.Size != c.At.Size() {
			t.Errorf("cell %d is at %v, %v, want %v", i, c.At, c.Lines.Size, want[i])
		}
		if len(c.Lines.Segments) == 0 {
			t.Errorf("cell %d has no lines", i)
		}
	}
}

// An analyzer's lines and a terminal's screen are recorded for the GPU, as
// lines in clip space laid over the frame and as a picture on a plane.
func TestSceneFrameRecordsAnalyzersAndTerminals(t *testing.T) {
	r, c := idleRack(t, "rta")
	looks(t, r, c, 0.2)
	f := gpuFrame(t, r, 400, 200)
	if len(f.Cells) != 2 || len(f.Cells[0].Lines.Segments) == 0 {
		t.Fatalf("the RTA recorded %d cells", len(f.Cells))
	}
	for _, v := range f.Cells[0].Lines.Segments[:2] {
		if v < -1 || v > 401 {
			t.Errorf("a bar's end at %v is off a 400 by 200 frame", v)
		}
	}
	set(t, r, r.selector, "termanim", "termanim-pick", "matrix")
	for range 5 {
		f = gpuFrame(t, r, 400, 200)
	}
	if len(f.Cells) != 1 || len(f.Cells[0].Quads) != 1 || f.Cells[0].Quads[0].Pic == nil {
		t.Fatalf("the terminal recorded %+v", f.Cells)
	}
}

// Water on the GPU gets the tank's surface, the size the CPU reads it at.
func TestSceneFrameCarriesTheWater(t *testing.T) {
	r := newRack(t)
	set(t, r, "bg-visual", "water")
	f := gpuFrame(t, r, 160, 100)
	if f.Water == nil || f.Water.Grid != attractor.WaterGrid || len(f.Water.Heights) != attractor.WaterGrid*attractor.WaterGrid {
		t.Fatalf("water %+v", f.Water)
	}
	set(t, r, "bg-visual", "")
	if f := gpuFrame(t, r, 160, 100); f.Water != nil {
		t.Error("water with BEHIND off")
	}
}

// A take records the pictures the GPU hands back, at the take's size.
func TestRecordTakesTheGPUsPictures(t *testing.T) {
	t.Chdir(t.TempDir())
	r, c := idleRack(t, "lorenz")
	set(t, r, recordGIFSwitch, "1")
	r.mu.Lock()
	r.press("btn rec-btn")
	r.mu.Unlock()
	asked := 0
	for range 40 {
		c.t = c.t.Add(time.Second / 30)
		f := gpuFrame(t, r, 320, 200)
		if f.Take != nil {
			asked++
			if f.Take.Size != image.Pt(320, 200) || f.Take.Crop.Size() != f.Take.Size {
				t.Fatalf("a take's frame asked at %v, %v of it", f.Take.Size, f.Take.Crop)
			}
			if m := f.Take.Into(); m != nil {
				f.Take.Done(m)
			}
			time.Sleep(5 * time.Millisecond) // the encoder's turn: the clock here is by hand
		}
	}
	gpuFrame(t, r, 320, 200)
	r.mu.Lock()
	r.press("btn rec-stop-btn")
	r.mu.Unlock()
	if asked < 10 || asked > 20 {
		t.Errorf("%d frames asked of the GPU in 1.3 s, want about %d a second", asked, attractor.RecGIFRate)
	}
	deadline := time.Now().Add(10 * time.Second)
	saved := ""
	for saved == "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		r.mu.Lock()
		saved = r.recSaved
		r.mu.Unlock()
	}
	if saved == "" {
		t.Fatal("the take was never written")
	}
	fl, err := os.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	defer fl.Close() //nolint:errcheck // read-only
	g, err := gif.DecodeAll(fl)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != asked || g.Config.Width != 320 {
		t.Errorf("the take is %d frames %d wide, want %d at %d", len(g.Image), g.Config.Width, asked, 320)
	}
}

// The page colors a model's lines by where they are on it, never by how
// far back they lie, so turning the torus round keeps every line's color.
// Its back half was drawn at half brightness.
func TestSceneFrameTorusBackIsAsBrightAsItsFront(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, "torus")
	colors := func(angle [3]float64) []float32 {
		r.scene.angle = angle
		f := gpuFrame(t, r, 320, 200)
		if len(f.Cells) != 1 {
			t.Fatalf("%d cells recorded", len(f.Cells))
		}
		seg := f.Cells[0].Lines.Segments
		var cs []float32
		for i := 0; i+rasterview.LinesVertex <= len(seg); i += rasterview.LinesVertex {
			cs = append(cs, seg[i+2]+seg[i+3]+seg[i+4])
		}
		slices.Sort(cs)
		return cs
	}
	front, back := colors([3]float64{0.6, 0, 0}), colors([3]float64{0.6 + math.Pi, 0, 0})
	if len(front) == 0 || len(front) != len(back) {
		t.Fatalf("%d and %d vertices recorded", len(front), len(back))
	}
	for i := range front {
		if math.Abs(float64(front[i]-back[i])) > 1e-4 {
			t.Fatalf("turned over, the torus's colors changed: %v became %v", front[i], back[i])
		}
	}
}
