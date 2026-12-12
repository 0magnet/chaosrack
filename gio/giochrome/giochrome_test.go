//go:build (cgo && unix) || js

package giochrome

import (
	"image"
	"testing"

	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/progterm/gioterm"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// surfaceFake is a tab of 1000 by 800 pixels at one pixel a Dp.
type surfaceFake struct{ layer any }

func (s *surfaceFake) Size() (image.Point, float32) { return image.Pt(1000, 800), 1 }
func (s *surfaceFake) LayerSet(l any)               { s.layer = l }
func (s *surfaceFake) Redraw()                      {}

// frame lays the layer out once through the router, as gioterm does.
func (s *surfaceFake) frame(t *testing.T, r *input.Router, ops *op.Ops) {
	t.Helper()
	l, ok := s.layer.(gioterm.SurfaceLayer)
	if !ok {
		t.Fatal("no layer on the tab")
	}
	ops.Reset()
	gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1000, 800)), Source: r.Source()}
	l(gtx, s)
	r.Frame(ops)
}

// The panel opens docked to the bottom, its body is the rack's area, and
// its DOCK buttons float and dock it.
func TestThePanelDocksAndFloats(t *testing.T) {
	s := &surfaceFake{}
	c := open(s)
	var r input.Router
	var ops op.Ops
	s.frame(t, &r, &ops)
	scene, panel := c.Areas(image.Pt(1000, 800))
	if panel.Max.Y != 800 || panel.Min.Y < 300 || scene.Max.Y > panel.Min.Y {
		t.Fatalf("scene %v panel %v", scene, panel)
	}
	c.panel.HeaderButtons[5].OnPress() // float
	s.frame(t, &r, &ops)
	scene, panel = c.Areas(image.Pt(1000, 800))
	if scene != image.Rect(0, 0, 1000, 800) || panel.Max.Y == 800 || panel.Empty() {
		t.Errorf("floating: scene %v panel %v", scene, panel)
	}
	c.panel.HeaderButtons[3].OnPress() // left
	s.frame(t, &r, &ops)
	if _, panel = c.Areas(image.Pt(1000, 800)); panel.Min.X != 0 || panel.Max.Y != 800 {
		t.Errorf("docked left: panel %v", panel)
	}
}

// Text typed in the equation window goes to the rack when Enter is pressed.
func TestTheEquationWindowSetsALine(t *testing.T) {
	s := &surfaceFake{}
	c := open(s)
	var r input.Router
	var ops op.Ops
	s.frame(t, &r, &ops)
	c.EquationShow([]rackcanvas.EquationLine{{ID: "custom-eq-0", Label: "dx/dt =", Text: "y"}})
	s.frame(t, &r, &ops)
	if c.equation == nil || len(c.eqEdits) != 1 || c.eqEdits[0].Text() != "y" {
		t.Fatal("the window did not open on the line")
	}
	r.Source().Execute(key.FocusCmd{Tag: c.eqEdits[0]})
	s.frame(t, &r, &ops)
	r.Queue(key.EditEvent{Range: key.Range{Start: 1, End: 1}, Text: "-x"}, key.Event{Name: key.NameReturn, State: key.Press})
	s.frame(t, &r, &ops)
	s.frame(t, &r, &ops)
	select {
	case e := <-c.Events():
		for e.ID == "" {
			e = <-c.Events()
		}
		if e.ID != "custom-eq-0" || e.Value != "y-x" {
			t.Errorf("set %q to %q", e.ID, e.Value)
		}
	default:
		t.Error("Enter set nothing")
	}
	c.InfoShow(racktui.ManualPage{Model: "Globe", ModelText: "A sphere."})
	s.frame(t, &r, &ops)
	if c.info == nil || c.info.Title != "Globe" {
		t.Error("no Info window")
	}
}
