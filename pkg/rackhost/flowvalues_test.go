package rackhost

import (
	"bytes"
	"image"
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// flowValues reads only the constants whose text is new, and gives what each control
// says all the same: turned, routed, of a cell, and as text that is no number.
func TestTheFlowsConstantsAreAsTheirControlsSay(t *testing.T) {
	r := newRack(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	check := func(when string) {
		t.Helper()
		got := r.flowValues()
		for id, p := range r.flow {
			_, err := strconv.ParseFloat(r.value(id), 32)
			v, ok := got[p.Value]
			if ok != (err == nil) || ok && v != float32(r.number(id)) {
				t.Errorf("%s: %s is %v, %v, its control %q", when, id, v, ok, r.value(id))
			}
		}
	}
	at := &r.ctls[r.byID["lorenz-r"]]
	check("at rest")
	at.Value = "20"
	check("turned")
	at.Value = "none"
	check("no number")
	at.Value = "28"
	r.mod.over = map[string]float64{"lorenz-r": 31}
	check("routed")
	r.cellOver = map[string]float64{"lorenz-r": 25}
	check("routed in a cell")
	r.mod.over = nil
	check("in a cell")
	r.cellOver = nil
	r.grid.hand.shared = map[string]string{"lorenz-r": "26"}
	check("shared by the cells")
	r.grid.hand.shared = nil
	check("at rest again")
}

func TestEveryFamilyIsFoundByItsMembers(t *testing.T) {
	r := newRack(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	families := 0
	look := func() {
		t.Helper()
		families = 0
		for i := range r.ctls {
			c := &r.ctls[i]
			if !isFamily(c.ID) || len(c.Options) == 0 {
				continue
			}
			families++
			if got := r.familyDial(c.Options[0]); got != c.ID {
				t.Errorf("%s's dial is %q, want %s", c.Options[0], got, c.ID)
			}
			for _, member := range c.Options {
				if dial, first := r.familyOf(member); dial != c.ID || first != c.Options[0] {
					t.Errorf("%s is of %q, %q, want %s", member, dial, first, c.ID)
				}
			}
		}
	}
	look()
	was := families
	if was == 0 {
		t.Fatal("no families")
	}
	late := r.ctls[r.familyDials()[0]]
	late.Options = []string{"late", "later"}
	r.ctls = append(r.ctls, racktui.Control{}, late)
	if dial, first := r.familyOf("later"); dial != late.ID || first != "late" {
		t.Errorf("a family added later is not found: %q, %q", dial, first)
	}
}

// A monitor's picture of a frame is kept while the frames look the same, for each size,
// and drawn again when one does not.
func TestAMonitorDrawsAFrameOnlyWhenItLooksNew(t *testing.T) {
	frame := func(x float32) *sceneframe.Frame {
		f := &sceneframe.Frame{Size: image.Pt(20, 10), Cells: []sceneframe.Cell{{At: image.Rect(0, 0, 20, 10)}}}
		f.Cells[0].Lines.Segments = []float32{x, 2, 1, 1, 1, x, 8, 1, 1, 1}
		return f
	}
	var mr monitorRaster
	drawn := func(f *sceneframe.Frame, w, h int) []byte {
		m := image.NewRGBA(image.Rect(0, 0, w, h))
		mr.draw(m, f, image.Rectangle{Max: f.Size})
		var fresh monitorRaster
		want := image.NewRGBA(m.Rect)
		fresh.draw(want, f, image.Rectangle{Max: f.Size})
		if !bytes.Equal(m.Pix, want.Pix) {
			t.Errorf("%d by %d is not drawn as a first one is", w, h)
		}
		return mr.pix[monitorView{image.Pt(w, h), image.Rectangle{Max: f.Size}}].pix
	}
	first := frame(4)
	a := drawn(first, 20, 10)
	drawn(first, 40, 20)
	drawn(frame(4), 20, 10)
	if mr.f != first {
		t.Error("a frame that looks the same is drawn again")
	}
	if b := drawn(frame(9), 20, 10); &a[0] != &b[0] {
		t.Error("a new frame takes new storage")
	}
	drawn(frame(9), 40, 20)
	drawn(frame(4), 40, 20)
}
