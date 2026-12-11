package controlsurface

import (
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// The page's picture lands on the surface where the surface has the same
// controls: a P-unit's box on the page maps onto its cell, and back.
func TestThePagesPictureLandsOnItsCells(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for ci, cell := range s.Layout.Cells {
		if cell.Kind != CellDial {
			continue
		}
		i := s.Shown(ci)
		if i < 0 {
			continue
		}
		b, ok := s.Picture.Ctls[s.Controls[i].ID]
		if !ok || b[2] < 100 || b[3] < 140 {
			continue
		}
		box, mod, ok := s.Page.BoxToSurface(b)
		if !ok || mod != cell.Module {
			t.Errorf("%s: page box %v lands in module %d, its cell is in %d", s.Controls[i].ID, b, mod, cell.Module)
			continue
		}
		at := image.Pt(int(box[0]+box[2]/2), int(box[1]+box[3]/2))
		if !at.In(cell.Rect.Inset(-4)) {
			t.Errorf("%s: the middle of its page box lands at %v, its cell is %v", s.Controls[i].ID, at, cell.Rect)
		}
		x, y := s.Page.ToPage(mod, box[0], box[1])
		if d := (x-b[0])*(x-b[0]) + (y-b[1])*(y-b[1]); d > 1 {
			t.Errorf("%s: back on the page at %.1f,%.1f, was %.1f,%.1f", s.Controls[i].ID, x, y, b[0], b[1])
		}
		checked++
	}
	if checked < 40 {
		t.Errorf("only %d cells checked", checked)
	}
	// The scopes' tubes are in their modules.
	for i, it := range s.Picture.Items {
		if it == nil || it.Canvas == 0 {
			continue
		}
		if _, mod, ok := s.Page.BoxToSurface([4]float64{it.X, it.Y, it.W, it.H}); !ok {
			t.Errorf("canvas item %d at %.0f,%.0f is in no module", i, it.X, it.Y)
		} else {
			t.Logf("canvas item %d is in %s", i, s.Layout.Modules[mod].Key)
		}
	}
}
