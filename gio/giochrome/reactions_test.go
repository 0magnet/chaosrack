//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"testing"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/op"
)

// The strip is up when asked for, a press is told to the rack with the note, and the
// field is empty after it.
func TestTheReactionStripTellsTheRack(t *testing.T) {
	s := &surfaceFake{}
	c := open(s)
	var r input.Router
	var ops op.Ops
	s.frame(t, &r, &ops)
	for len(c.events) > 0 {
		<-c.events
	}
	_, panel := c.Areas(image.Pt(1000, 800))
	at := f32.Pt(float32(panel.Min.X+30), float32(panel.Min.Y)-panelHeader-12)
	press := func() {
		r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at})
		s.frame(t, &r, &ops)
		s.frame(t, &r, &ops)
	}
	press()
	if len(c.events) > 0 {
		t.Fatal("a strip that is not up was pressed")
	}
	c.ReactionsShow(true)
	s.frame(t, &r, &ops)
	c.strip.note.SetText("slower")
	press()
	if len(c.events) == 0 {
		t.Fatal("no press came")
	}
	e := <-c.events
	if e.Reaction == nil || e.Reaction.Kind != "up" || e.Reaction.Note != "slower" || c.strip.note.Text() != "" {
		t.Errorf("event %+v, note %q", e, c.strip.note.Text())
	}
}
