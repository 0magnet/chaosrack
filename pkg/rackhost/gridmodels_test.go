package rackhost

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// With FOCUS on a cell MODEL chooses that cell's model and stays on it: the
// panel has that model's knobs, and the rack keeps its own.
func TestModelTurnedInFocusIsTheCellsAlone(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", "grid-lbl", "0", r.selector, "torus", "view-n", "2")
	gridShot(t, r)
	before := gridShot(t, r).Px
	set(t, r, "grid-focus", "2", r.selector, "polyhedron")
	if at, model := panelAt(t, r, r.selector), panelAt(t, r, "grid-focus"); at != "polyhedron" || model != "2" {
		t.Errorf("MODEL shows %s and FOCUS %s", at, model)
	}
	r.mu.Lock()
	if r.model() != "torus" || r.panelModel() != "polyhedron" || r.grid.hand.panelOf != "polyhedron" {
		t.Errorf("the rack draws %s, the panel is of %s with bank %s", r.model(), r.panelModel(), r.grid.hand.panelOf)
	}
	r.mu.Unlock()
	after := gridShot(t, r).Px
	for i := range 4 {
		if same := bytes.Equal(cellBytes(before, i), cellBytes(after, i)); same != (i != 1) {
			t.Errorf("cell %d drawn as before: %v", i, same)
		}
	}
	set(t, r, "polyhedron-dim", "2", "grid-focus", "0")
	if at := panelAt(t, r, r.selector); at != "torus" {
		t.Errorf("with FOCUS on all MODEL shows %s", at)
	}
	r.mu.Lock()
	if v, ok := r.grid.hand.cells.Own(1, "polyhedron-dim"); !ok || v != 2 {
		t.Errorf("cell B's solid is %v, %v", v, ok)
	}
	if lit := r.cellClearLit(); len(lit) == 0 {
		t.Error("C is dark with something to clear")
	}
	r.mu.Unlock()
	set(t, r, "grid-focus", "2", "cell-clear", "1")
	if at := panelAt(t, r, r.selector); at != "torus" {
		t.Errorf("cleared, MODEL shows %s", at)
	}
	r.mu.Lock()
	if lit := r.cellClearLit(); len(lit) != 0 {
		t.Error("C is lit with nothing to clear")
	}
	r.mu.Unlock()
	set(t, r, "grid-focus", "0")
	if got := gridShot(t, r).Px; !bytes.Equal(cellBytes(before, 1), cellBytes(got, 1)) {
		t.Error("cleared, cell B is not drawn as it was")
	}
	set(t, r, "grid-focus", "2", "grid-back", "1")
	if at := panelAt(t, r, r.selector); at != "polyhedron" {
		t.Errorf("BACK put MODEL on %s", at)
	}
}

// A model of a family is chosen by its lettered dial, a cell's too.
func TestAFamilysMemberInACell(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "view-n", "1", "grid-focus", "2")
	r.mu.Lock()
	err := r.playModel("sprottd")
	own, shared := r.grid.hand.cells.OwnModel(1), r.model()
	r.mu.Unlock()
	if err != nil || own != "sprottd" || shared != "lorenz" {
		t.Errorf("cell B draws %q, the rack %q: %v", own, shared, err)
	}
}

// Every model a cell can have is drawn there, and those that stand only once
// leave their cell empty.
func TestEveryModelInACell(t *testing.T) {
	r, c := toneRack(t, "torus")
	set(t, r, "auto-rotate", "0", "grid-lbl", "0", "view-n", "1", "grid-focus", "2")
	r.mu.Lock()
	keys := r.ctls[r.byID[r.selector]].Options
	r.mu.Unlock()
	for _, key := range keys {
		if key == "torus" || key == "" {
			continue
		}
		set(t, r, "grid-focus", "2", r.selector, key, "grid-focus", "0") // without its outline
		if key == "waterfall" {
			set(t, r, "grid-focus", "2", "wfall-src", "1", "grid-focus", "0") // live: there is no sweep
		}
		lit := 0
		for n := 0; n < 3 || n < 90 && lit == 0 && attractor.GridModelStands(key); n++ {
			c.t = c.t.Add(40 * time.Millisecond)
			lit = 0
			m := gridShot(t, r)
			for y := range gridH {
				for x := gridW/2 + 2; x < gridW; x++ {
					if p := m.Px[3*(y*gridW+x):]; p[0] != sceneBack.R || p[1] != sceneBack.G || p[2] != sceneBack.B {
						lit++
					}
				}
			}
		}
		stands := attractor.GridModelStands(key)
		if !stands && lit > 0 {
			t.Errorf("%s stands only once and lit %d points", key, lit)
		}
		if stands && lit == 0 {
			t.Errorf("%s drew nothing", key)
		}
	}
}

// Model Out plays the focused cell's model, at its settings, and goes over to
// it without a step.
func TestModelOutPlaysTheFocusedCell(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "view-n", "1", "grid-focus", "2", r.selector, "rossler", "rossler-c", "9")
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.model.want != "rossler" || s.model.cell != 1 {
		t.Fatalf("Model Out plays %s of cell %d", s.model.want, s.model.cell)
	}
	var c float32
	s.model.params.Use(func() {
		for k, p := range dynamics.Constants("rossler") {
			if p.ID == "rossler-c" {
				c = attractor.GridConstants("rossler", nil)[k]
			}
		}
	})
	if c != 9 {
		t.Errorf("at c = %v", c)
	}
	play := func(n int) []float32 {
		s.model.render(&s.mo, n)
		return append([]float32(nil), s.mo[0]...)
	}
	play(48000)
	a := play(480)
	s.model.want, s.model.cell = "lorenz", -1
	b := play(480)
	step := float64(0)
	for i := 1; i < len(a); i++ {
		step = max(step, math.Abs(float64(a[i]-a[i-1])))
	}
	if jump := math.Abs(float64(b[0] - a[len(a)-1])); jump > 2*step+0.01 {
		t.Errorf("the change steps by %v, the signal by %v", jump, step)
	}
}

// A link's own models come up in their cells, in all three of its forms.
func TestALinksCellModels(t *testing.T) {
	r := newRack(t)
	if _, _, _, err := r.LinkLoad("lorenz&vw=2&cs=B:.m:henon;C:.m:rossler,c:9;D:.m:pong", false); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	c := &r.grid.hand.cells
	if c.OwnModel(1) != "henon" || c.OwnModel(2) != "rossler" || c.OwnModel(3) != "pong" {
		t.Errorf("cells %q %q %q", c.OwnModel(1), c.OwnModel(2), c.OwnModel(3))
	}
	if v, ok := c.Own(2, "rossler-c"); !ok || v != 9 {
		t.Errorf("Rössler's c is %v", v)
	}
}
