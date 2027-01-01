//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"testing"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// What a hand does on a picture over the windows goes to the rack, on the panel's own bar
// too and until it lets go, and beside the picture nothing does.
func TestTheHandOnAFloatGoesToTheRack(t *testing.T) {
	s := &surfaceFake{}
	c := open(s)
	var r input.Router
	var ops op.Ops
	s.frame(t, &r, &ops)
	_, panel := c.Areas(image.Pt(1000, 800))
	bar := image.Pt(panel.Min.X+40, panel.Min.Y-8)
	at := image.Rectangle{Min: bar.Sub(image.Pt(20, 50)), Max: bar.Add(image.Pt(100, 50))}
	c.FloatSet([]rackcanvas.Float{{Image: image.NewRGBA(at), At: at}})
	s.frame(t, &r, &ops)
	did := func(kind pointer.Kind, buttons pointer.Buttons, p image.Point) (out []glterm.MouseEvent) {
		r.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: buttons, Position: f32.Pt(float32(p.X), float32(p.Y))})
		s.frame(t, &r, &ops)
		for {
			select {
			case e := <-c.events:
				if e.Pointer != nil {
					out = append(out, *e.Pointer)
				}
				continue
			default:
			}
			return out
		}
	}
	did(pointer.Move, 0, bar)
	if got := did(pointer.Press, pointer.ButtonPrimary, bar); len(got) != 1 || got[0].Action != glterm.Press || got[0].Button != glterm.ButtonLeft || int(got[0].X) != bar.X || int(got[0].Y) != bar.Y {
		t.Fatalf("a press on the bar under it is %+v", got)
	}
	out := at.Min.Sub(image.Pt(0, 90))
	if got := did(pointer.Move, pointer.ButtonPrimary, out); len(got) != 1 || got[0].Action != glterm.Move || int(got[0].Y) != out.Y {
		t.Errorf("a drag beyond it is %+v", got)
	}
	if got := did(pointer.Release, 0, out); len(got) == 0 || got[0].Action != glterm.Release || got[0].Button != glterm.ButtonLeft {
		t.Errorf("letting go is %+v", got)
	}
	did(pointer.Move, 0, out)
	if got := did(pointer.Press, pointer.ButtonPrimary, out); len(got) != 0 {
		t.Errorf("a press beside it is %+v", got)
	}
	did(pointer.Release, 0, out)
	c.FloatSet(nil)
	s.frame(t, &r, &ops)
	if got := did(pointer.Press, pointer.ButtonPrimary, bar); len(got) != 0 {
		t.Errorf("with it gone a press is %+v", got)
	}
}
