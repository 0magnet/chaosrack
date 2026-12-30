//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"math"
	"testing"

	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/progterm/gioterm"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// surfaceFake is a tab of 1000 by 800 pixels at one pixel a Dp.
type surfaceFake struct{ layer any }

func (s *surfaceFake) Size() (image.Point, float32) { return image.Pt(1000, 800), 1 }
func (s *surfaceFake) LayerSet(l any)               { s.layer = l }
func (s *surfaceFake) Redraw()                      {}
func (s *surfaceFake) Interrupt()                   {}

// frame lays the layer out once through the router, as gioterm does.
func (s *surfaceFake) frame(t *testing.T, r *input.Router, ops *op.Ops) {
	t.Helper()
	l, ok := s.layer.(gioterm.SurfaceLayer)
	if !ok {
		t.Fatal("no layer on the tab")
	}
	ops.Reset()
	gtx := layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1000, 800)), Source: r.Source()}
	// The terminal, which can have the keys.
	event.Op(ops, s)
	for {
		if _, ok := gtx.Event(key.FocusFilter{Target: s}); !ok {
			break
		}
	}
	l(gtx, s)
	r.Frame(ops)
}

// The panel opens docked to the bottom of the page's frame, its body is the
// rack's area, and its DOCK buttons float and dock it. The frame is the
// page's terminal screen: 2px in, whole cells, 2px past the bottom.
func TestThePanelDocksAndFloats(t *testing.T) {
	s := &surfaceFake{}
	c := open(s)
	var r input.Router
	var ops op.Ops
	s.frame(t, &r, &ops)
	f := pageFrame(1000, 800)
	left, bottom := int(f.X), int(f.Y+f.H)
	whole := image.Rect(left, int(f.Y), int(math.Round(f.X+f.W)), bottom)
	scene, panel := c.Areas(image.Pt(1000, 800))
	if panel.Max.Y != bottom || panel.Min.Y < 200 || scene.Max.Y > panel.Min.Y {
		t.Fatalf("scene %v panel %v", scene, panel)
	}
	c.panel.HeaderButtons[6].OnPress() // float
	s.frame(t, &r, &ops)
	scene, panel = c.Areas(image.Pt(1000, 800))
	if scene != whole || panel.Max.Y == bottom || panel.Empty() {
		t.Errorf("floating: scene %v panel %v", scene, panel)
	}
	c.panel.HeaderButtons[4].OnPress() // left
	s.frame(t, &r, &ops)
	if _, panel = c.Areas(image.Pt(1000, 800)); panel.Min.X != left || panel.Max.Y != bottom {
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

// With a model on screen Info is its description; switched off it is the
// bay's manual, titled for the bay, each control by address.
func TestInfoIsTheModelOrTheBaysManual(t *testing.T) {
	on := racktui.ManualPage{Model: "Globe", ModelText: "A sphere.\n\nOf points.", Bay: 2, Title: "Bay 2"}
	if got := infoTitle(on); got != "Globe" {
		t.Errorf("on: titled %q", got)
	}
	if p := infoParas(on); len(p) != 2 || p[0].text != "A sphere." {
		t.Errorf("on: says %+v", p)
	}
	off := racktui.ManualPage{Bay: 2, Title: "Bay 2 · View", Mods: []manual.Module{{
		Name: "View", Range: "2.1-2.4", About: "Turns the view.",
		Cells: []manual.Cell{{Loc: "2.1.1", Tip: "X rate."}, {Loc: "2.1.2", Tip: "X rate."}},
	}}}
	if got := infoTitle(off); got != "Bay 2 — manual" {
		t.Errorf("off: titled %q", got)
	}
	p := infoParas(off)
	if len(p) != 7 || !p[0].title || p[1].text != "VIEW  2.1-2.4" || !p[3].address || p[6].text != "As 2.1.1." {
		t.Errorf("off: says %+v", p)
	}
}
