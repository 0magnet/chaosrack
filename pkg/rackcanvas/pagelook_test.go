package rackcanvas

import (
	"image"
	"strconv"
	"testing"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// A knob's body is the page's style: lit at its top left, darker at its
// bottom right, and as round as its box.
func TestAKnobBodyIsLitFromTheTopLeft(t *testing.T) {
	k := pageKnobKey{w: 64, h: 64, fill: 0x3a3a3a, border: 0x111111}
	s, err := knobRound(k, 76.6, 64/76.6)
	if err != nil {
		t.Fatal(err)
	}
	mid := s.Rect.Dx() / 2
	lit, dark := s.RGBAAt(mid-10, mid-12), s.RGBAAt(mid+14, mid+14)
	if lit.R <= dark.R+30 {
		t.Errorf("top left %v, bottom right %v", lit, dark)
	}
	if corner := s.RGBAAt(1, 1); corner.A > 40 {
		t.Errorf("the sprite's corner is %v", corner)
	}
}

// A word in a tall narrow box is written down it, one letter under another,
// as the page writes a cell's label, though the catalog does not mark it
// vertical.
func TestATallWordIsWrittenDown(t *testing.T) {
	c := canvasLookNew(t, true)
	img := image.NewRGBA(image.Rect(0, 0, 60, 80))
	c.Image, c.scale = img, 1
	white := 0xffffff
	box := image.Rect(20, 10, 30, 70)
	c.pageText(-1, &rackpic.Item{W: 10, H: 60, Text: "KNOB", Ink: &white}, box, img.Rect)
	ink := image.Rectangle{}
	for y := range 80 {
		for x := range 60 {
			if img.RGBAAt(x, y).R != 0 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if ink.Empty() || ink.Dy() < 3*ink.Dx() || !ink.In(box.Inset(-2)) {
		t.Fatalf("the word's ink is %v in the box %v", ink, box)
	}
}

// A label whose element holds its switch first is printed after the switch,
// and one with nothing before it where its box starts.
func TestALabelStartsAfterItsSwitch(t *testing.T) {
	label := &rackpic.Item{X: 10, Y: 0, W: 100, H: 18, Text: "Power"}
	sw := &rackpic.Item{X: 10, Y: 1, W: 29, H: 15}
	next := &rackpic.Item{X: 10, Y: 20, W: 100, H: 18, Text: "Rack bay"}
	items := []*rackpic.Item{label, sw, next}
	if x, ok := textStart(items, 0); !ok || x != 10+29+pageTextGap {
		t.Errorf("Power starts at %v, %v", x, ok)
	}
	if _, ok := textStart(items, 2); ok {
		t.Error("Rack bay, with nothing in its box, was moved")
	}
}

// controlInView is a control the page shows in view that test says is
// wanted, and the middle of its box in the image.
func controlInView(t *testing.T, c *Canvas, want func(i int) bool) (int, image.Point) {
	t.Helper()
	for id, b := range c.surf.Picture.Ctls {
		i, ok := c.surf.Index(id)
		if !ok || !want(i) {
			continue
		}
		r := c.pageToDevice(b[0], b[1], b[2], b[3])
		at := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
		if r.In(c.content) && c.pageControlAt(c.deviceToPage(float64(at.X), float64(at.Y))) == i {
			return i, at
		}
	}
	t.Fatal("no such control in view")
	return 0, image.Point{}
}

// The page look draws the page's panel as wide as the window, turns a knob
// dragged, redrawing little, and throws a switch clicked.
func TestThePageLookDrawsAndTakesTheHand(t *testing.T) {
	c := canvasLookNew(t, true)
	if !c.pageOn() {
		t.Fatal("the page look is not on")
	}
	if w, _ := c.contentSize(); w < 880 || w > 900 {
		t.Fatalf("the page is %d pixels wide in a window of 900", w)
	}
	if got := c.Draw(image.Pt(900, 700), 1); len(got) != 0 {
		t.Fatalf("a still frame redrew %v", got)
	}
	dial, at := controlInView(t, c, func(i int) bool {
		ctl := &c.surf.Controls[i]
		// Below its top, so a drag up turns it.
		v, err := strconv.ParseFloat(ctl.Value, 64)
		return !ctl.IsSwitch && !ctl.IsSelect && !ctl.IsText && ctl.Max > ctl.Min && err == nil && v < ctl.Max-(ctl.Max-ctl.Min)/10
	})
	before := c.surf.Controls[dial].Value
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y - 30), Action: glterm.Move})
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y - 30), Button: glterm.ButtonLeft, Action: glterm.Release})
	if c.surf.Controls[dial].Value == before {
		t.Fatalf("dragging %s up left it at %s", c.surf.Controls[dial].ID, before)
	}
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	got := c.Draw(image.Pt(900, 700), 1)
	if len(got) == 0 || area(got) > 900*700/4 {
		t.Fatalf("a knob's turn redrew %v (%d pixels)", got, area(got))
	}

	sw, at := controlInView(t, c, func(i int) bool { return c.surf.Controls[i].IsSwitch })
	was := c.surf.Controls[sw].Value
	click(c, at)
	if c.surf.Controls[sw].Value == was {
		t.Fatalf("a click on %s left it at %s", c.surf.Controls[sw].ID, was)
	}

	c.Key(glterm.KeyEvent{Rune: 'l', Mods: glterm.Alt})
	if c.pageOn() {
		t.Fatal("Alt+L left the page look on")
	}
	if got := c.Draw(image.Pt(900, 700), 1); len(got) != 1 || got[0] != c.Image.Rect {
		t.Fatalf("changing the look redrew %v", got)
	}
}

// Alt+T opens the model's text controls in turn on the status line, which the
// page types in a window of its own.
func TestThePageLookTypesIntoATextControl(t *testing.T) {
	c := canvasLookNew(t, true)
	sel, _ := c.surf.Index("bay-visual-0-sel-all")
	if err := c.surf.Set(sel, "custom"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	c.Draw(image.Pt(900, 700), 1)
	c.Key(glterm.KeyEvent{Rune: 't'})
	if c.edit != nil {
		t.Fatal("plain T opened a text control, not a note as on the page")
	}
	c.KeyRelease(glterm.KeyEvent{Rune: 't'})
	c.Key(glterm.KeyEvent{Rune: 't', Mods: glterm.Alt})
	eq, _ := c.surf.Index("custom-eq-0")
	if c.edit == nil || c.edit.control != eq {
		t.Fatalf("Alt+T opened %+v, want custom-eq-0", c.edit)
	}
	was := c.surf.Controls[eq].Value
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnd})
	c.Key(glterm.KeyEvent{Rune: '1'})
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	if c.surf.Controls[eq].Value != was+"1" {
		t.Fatalf("Enter set %q, was %q", c.surf.Controls[eq].Value, was)
	}
}
