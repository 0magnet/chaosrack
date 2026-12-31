//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"io"
	"strings"
	"testing"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/io/transfer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/progterm/gioterm"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// A list dropped on the model or on the panel goes to the rack, also when the rack is
// behind, and the target lets the pointer through to what is under it.
func TestFilesDroppedAnywhereGoToTheRack(t *testing.T) {
	s := &surfaceFake{}
	c := open(s)
	var r input.Router
	var ops op.Ops
	source := new(int)
	offered := transfer.SourceFilter{Target: source, Type: "text/uri-list"}
	s.layer = gioterm.SurfaceLayer(func(gtx layout.Context, keys event.Tag) {
		c.layout(gtx, keys)
		defer clip.Rect(image.Rect(0, 40, 20, 60)).Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, source)
		for {
			e, ok := gtx.Event(offered)
			if !ok {
				break
			}
			if _, ok := e.(transfer.RequestEvent); ok {
				gtx.Execute(transfer.OfferCmd{Tag: source, Type: offered.Type, Data: io.NopCloser(strings.NewReader("file:///a.mp3"))})
			}
		}
	})
	frame := func() { s.frame(t, &r, &ops) }
	frame()
	frame()
	_, panel := c.Areas(image.Pt(1000, 800))
	for _, at := range []f32.Point{{X: 500, Y: 100}, {X: float32(panel.Min.X + 90), Y: float32(panel.Min.Y + 90)}} {
		for len(c.events) < cap(c.events) {
			c.send(rackcanvas.ChromeEvent{})
		}
		from := f32.Pt(10, 50)
		r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from},
			pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from})
		frame()
		r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at})
		for range 3 {
			frame()
		}
		for len(c.events) > 0 {
			if e := <-c.events; e.Dropped != "" {
				t.Fatal("a full channel took a drop")
			}
		}
		frame()
		if len(c.events) != 1 {
			t.Fatalf("at %v the rack is told %d things", at, len(c.events))
		}
		if e := <-c.events; e.Dropped != "file:///a.mp3" {
			t.Errorf("at %v the rack is told %+v", at, e)
		}
	}
}
