//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"
	"testing"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/op"

	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// searchRig is a chrome with a frame drawn, and the hands on it.
type searchRig struct {
	t   *testing.T
	s   *surfaceFake
	c   *Chrome
	r   input.Router
	ops op.Ops
}

func searchRigNew(t *testing.T) *searchRig {
	g := &searchRig{t: t, s: &surfaceFake{}}
	g.c = open(g.s)
	g.frames()
	g.r.Source().Execute(key.FocusCmd{Tag: g.s}) // the terminal has the keys, as in the window
	g.frames()
	return g
}

func (g *searchRig) frames() {
	for range 3 {
		g.s.frame(g.t, &g.r, &g.ops)
	}
}

func (g *searchRig) press(at image.Point) {
	p := f32.Pt(float32(at.X), float32(at.Y))
	g.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p})
	g.frames()
}

func (g *searchRig) glass() {
	at := g.c.search.glass
	g.press(at.Min.Add(at.Size().Div(2)))
}

func (g *searchRig) typed(words string) {
	n := len([]rune(g.c.search.bar.edit.Text()))
	g.r.Queue(key.EditEvent{Range: key.Range{Start: 0, End: n}, Text: words})
	g.frames()
}

func (g *searchRig) key(name key.Name) {
	g.r.Queue(key.Event{Name: name, State: key.Press}, key.Event{Name: name, State: key.Release})
	g.frames()
}

// events takes what the rack was told.
func (g *searchRig) events() (read bool, picked *panelsearch.Entry) {
	for len(g.c.events) > 0 {
		e := <-g.c.events
		read = read || e.SearchRead
		if e.SearchPicked != nil {
			picked = e.SearchPicked
		}
	}
	return read, picked
}

var searchEntries = []panelsearch.Entry{
	{Address: "2.4.3", ID: "camera-zoom", Label: "Zoom", Module: "View", Text: "Zoom — how near the model is."},
	{Address: "9.4.3", ID: "fx-pit-harm", Label: "Harmony", Module: "Effects", Text: "Harmony — a second note."},
	{ID: "chen-a", Label: "a", Module: "visual", Owner: "chen", OwnerLabel: "Chen"},
	{Kind: panelsearch.Model, ID: "zoomer", Label: "Zoomer", Module: "Maps"},
	{Kind: panelsearch.Passage, ID: "p.zooming", Label: "Zooming", Text: "Zooming in on the manual."},
}

// The glass opens the field with the cursor in it, the keys choose and pick, and
// the terminal has the keys again afterwards.
func TestTheSearchFieldPicksByKeys(t *testing.T) {
	g := searchRigNew(t)
	before := g.c.panel.HeaderButtons
	g.glass()
	if read, _ := g.events(); !g.c.search.open || !read || !g.r.Source().Focused(&g.c.search.bar.edit) {
		t.Fatalf("open %v, asked for the entries %v", g.c.search.open, read)
	}
	g.c.SearchTake(searchEntries)
	g.typed("zoom")
	if rows := g.c.search.bar.rows; len(rows) != 2 || rows[0].ID != "camera-zoom" || rows[1].ID != "zoomer" {
		t.Fatalf("found %+v", rows)
	}
	g.key(key.NameDownArrow)
	if g.c.search.bar.at != 1 {
		t.Errorf("Down chose row %d", g.c.search.bar.at)
	}
	g.key(key.NameUpArrow)
	g.key(key.NameReturn)
	if _, picked := g.events(); picked == nil || picked.ID != "camera-zoom" || g.c.search.open {
		t.Errorf("picked %+v, open %v", picked, g.c.search.open)
	}
	if !g.r.Source().Focused(g.s) {
		t.Error("the terminal did not get the keys back")
	}
	if len(before) != len(g.c.panel.HeaderButtons) {
		t.Error("the bar changed")
	}
}

// Escape, a second press of the glass and a press elsewhere with nothing typed
// close the field; one with something typed does not.
func TestTheSearchFieldCloses(t *testing.T) {
	g := searchRigNew(t)
	g.c.SearchTake(searchEntries)
	for name, shut := range map[string]func(){
		"Escape":       func() { g.key(key.NameEscape) },
		"second press": g.glass,
		"elsewhere":    func() { g.press(image.Pt(500, 60)) },
	} {
		g.glass()
		if !g.c.search.open {
			t.Fatalf("%s: not open", name)
		}
		shut()
		if g.c.search.open || !g.r.Source().Focused(g.s) {
			t.Errorf("%s: open %v, or the keys are not back", name, g.c.search.open)
		}
	}
	g.glass()
	g.typed("zoom")
	g.press(image.Pt(500, 60))
	if !g.c.search.open {
		t.Error("a press elsewhere closed a field with words in it")
	}
}

// A press picks a row; another model's knob says so and offers the model; and a
// panel down to its bar is brought back.
func TestTheSearchListIsPressed(t *testing.T) {
	g := searchRigNew(t)
	g.c.SearchTake(searchEntries)
	g.glass()
	g.typed("chen")
	at := g.c.search.glass
	first := image.Pt(at.Min.X-60, at.Max.Y+16)
	g.press(first)
	if s := &g.c.search; !s.open || s.bar.say == "" || len(s.bar.rows) != 1 || s.bar.rows[0].Kind != panelsearch.Model {
		t.Fatalf("a knob of Chen: open %v, says %q, rows %+v", s.open, s.bar.say, s.bar.rows)
	}
	g.key(key.NameReturn)
	if _, picked := g.events(); picked == nil || picked.ID != "chen" || g.c.search.open {
		t.Errorf("then picked %+v", picked)
	}
	panelHide(g.c.panel)
	g.frames()
	if !g.c.search.glass.Empty() {
		t.Error("a glass under the ▤ button")
	}
	// The Info window's field is there without the bar.
	g.c.InfoShow(racktui.ManualPage{Model: "Globe", ModelText: "A sphere."})
	g.frames()
	g.r.Source().Execute(key.FocusCmd{Tag: &g.c.search.info.edit})
	g.frames()
	g.r.Queue(key.EditEvent{Text: "9.4.3"})
	g.frames()
	g.key(key.NameReturn)
	if _, picked := g.events(); picked == nil || picked.ID != "fx-pit-harm" || g.c.panel.Min {
		t.Errorf("minimized: picked %+v, still down %v", picked, g.c.panel.Min)
	}
}

// The Info window's field looks through the whole manual.
func TestTheInfoWindowIsSearched(t *testing.T) {
	g := searchRigNew(t)
	g.c.InfoShow(racktui.ManualPage{Model: "Globe", ModelText: "A sphere."})
	g.frames()
	f := &g.c.search.info
	g.r.Source().Execute(key.FocusCmd{Tag: &f.edit})
	g.frames()
	g.r.Queue(key.EditEvent{Text: "zoom"})
	g.frames()
	if read, _ := g.events(); !read {
		t.Error("the entries were not asked for")
	}
	g.c.SearchTake(searchEntries)
	g.frames()
	if len(f.rows) != 3 {
		t.Fatalf("found %+v", f.rows)
	}
	g.key(key.NameReturn)
	if _, picked := g.events(); picked == nil || picked.ID != "camera-zoom" || !g.r.Source().Focused(g.s) {
		t.Errorf("picked %+v", picked)
	}
}

// An Info window that lies over the panel, as on a phone, closes when it went to a
// control, and one beside it stays.
func TestTheInfoWindowStepsAside(t *testing.T) {
	g := searchRigNew(t)
	g.c.InfoShow(racktui.ManualPage{Model: "Globe", ModelText: "A sphere."})
	g.frames()
	p := g.c.panel.Frame()
	g.c.info.MoveRaw(p.X, p.Y-460-20)
	if g.c.infoCovering() {
		t.Error("covering from above the panel")
	}
	g.c.info.MoveRaw(p.X, p.Y)
	g.c.info.ResizeRaw(p.W*0.9, 400)
	if !g.c.infoCovering() {
		t.Fatalf("not covering: %+v over %+v", g.c.info.Frame(), p)
	}
	g.r.Source().Execute(key.FocusCmd{Tag: &g.c.search.info.edit})
	g.frames()
	g.c.SearchTake(searchEntries)
	g.r.Queue(key.EditEvent{Text: "zoom"})
	g.frames()
	g.key(key.NameReturn)
	if g.c.info != nil && !g.c.info.Closed() {
		t.Error("the Info window still lies over what it went to")
	}
	off := false
	for len(g.c.events) > 0 {
		e := <-g.c.events
		off = off || e.ID == "show-info" && e.Value == "0"
	}
	if !off {
		t.Error("the Info switch was left on")
	}
}

var _ rackcanvas.SearchField = (*Chrome)(nil)
