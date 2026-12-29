package rackcanvas

import (
	"image"
	"strconv"
	"strings"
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

// Of the controls that share a cell's box the first on the panel is under the
// pointer, every time.
func TestAControlSharingACellIsFoundEveryTime(t *testing.T) {
	c := canvasLookNew(t, true)
	b := c.surf.Picture.Ctls["loop-lvl1"]
	if b != c.surf.Picture.Ctls["loop-mute1"] {
		t.Skip("they no longer share a box")
	}
	want, _ := c.surf.Index("loop-lvl1")
	for range 50 {
		if got := c.pageControlAt(b[0]+b[2]/2, b[1]+b[3]/2); got != want {
			t.Fatalf("found %s", c.surf.Controls[got].ID)
		}
	}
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
	paths := map[int][]image.Point{}
	dial, _ := controlInView(t, c, func(i int) bool {
		ctl := &c.surf.Controls[i]
		// Below its top, so a drag up turns it.
		v, err := strconv.ParseFloat(ctl.Value, 64)
		if ctl.IsSwitch || ctl.IsSelect || ctl.IsText || ctl.Max <= ctl.Min || err != nil || v >= ctl.Max-(ctl.Max-ctl.Min)/10 ||
			strings.HasPrefix(ctl.ID, "rotation-controls-") { // whose outer knob is the model's angle
			return false
		}
		paths[i] = knobTurnPath(c, i)
		return paths[i] != nil
	})
	before, path := c.surf.Controls[dial].Value, paths[dial]
	c.Pointer(glterm.MouseEvent{X: float32(path[0].X), Y: float32(path[0].Y), Action: glterm.Move})
	c.Pointer(glterm.MouseEvent{X: float32(path[0].X), Y: float32(path[0].Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	for _, p := range path[1:] {
		c.Pointer(glterm.MouseEvent{X: float32(p.X), Y: float32(p.Y), Action: glterm.Move})
	}
	end := path[len(path)-1]
	c.Pointer(glterm.MouseEvent{X: float32(end.X), Y: float32(end.Y), Button: glterm.ButtonLeft, Action: glterm.Release})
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

// knobTurnPath is a quarter turn clockwise round control i's knob, from its
// left over its top, as a hand turns the page's knobs, or nil where the knob
// is not drawn or a point of the turn is not on it.
func knobTurnPath(c *Canvas, i int) []image.Point {
	b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	if !ok {
		return nil
	}
	box := c.pageToDevice(b[0], b[1], b[2], b[3])
	k := c.pageKnobItem(c.deviceToPage(float64(box.Min.X+box.Max.X)/2, float64(box.Min.Y+box.Max.Y)/2))
	if k < 0 {
		return nil
	}
	it := c.surf.Picture.Items[k]
	r := c.pageToDevice(it.X, it.Y, it.W, it.H)
	ctr, rad := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2), r.Dx()/4
	path := []image.Point{ctr.Sub(image.Pt(rad, 0)), ctr.Sub(image.Pt(0, rad)), ctr.Add(image.Pt(rad, 0))}
	for _, p := range path {
		x, y := float64(p.X), float64(p.Y)
		if !p.In(c.content) || c.pageControlAt(c.deviceToPage(x, y)) != i || c.pageKnobItem(c.deviceToPage(x, y)) != k {
			return nil
		}
		if mark, _ := c.pageHandAt(x, y); mark != "" {
			return nil
		}
	}
	return path
}

// Enter over a knob opens a field with its value, as the page's readout
// takes a typed number, and Enter again sets what was typed.
func TestEnterTypesAValueIntoTheKnobUnderThePointer(t *testing.T) {
	c := canvasLookNew(t, true)
	c.Draw(image.Pt(900, 700), 1)
	knob, path := -1, []image.Point(nil)
	for i := range c.surf.Controls {
		ctl := &c.surf.Controls[i]
		if ctl.IsSwitch || ctl.IsSelect || ctl.IsText || ctl.Max <= ctl.Min {
			continue
		}
		if path = knobTurnPath(c, i); path != nil {
			knob = i
			break
		}
	}
	if knob < 0 {
		t.Fatal("no knob in view")
	}
	ctl := &c.surf.Controls[knob]
	at := path[1]
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Action: glterm.Move})
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	if c.edit == nil || c.edit.control != knob {
		t.Fatalf("Enter over %s opened %+v", ctl.ID, c.edit)
	}
	if string(c.edit.buf) != ctl.Value {
		t.Errorf("the field holds %q, %s is at %q", string(c.edit.buf), ctl.ID, ctl.Value)
	}
	for range c.edit.buf {
		c.Key(glterm.KeyEvent{Key: glterm.KeyBackspace})
	}
	want := strconv.FormatFloat((ctl.Min+ctl.Max)/2, 'g', -1, 64)
	for _, r := range want {
		c.Key(glterm.KeyEvent{Rune: r})
	}
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	if c.edit != nil || ctl.Value != want {
		t.Fatalf("Enter set %s to %q, want %q (field %+v)", ctl.ID, ctl.Value, want, c.edit)
	}
}

// Without a Chrome to show tooltips, the page's title for the knob under
// the pointer is on the status line.
func TestTheStatusLineCarriesTheTitleWithoutAChrome(t *testing.T) {
	c := canvasLookNew(t, true)
	c.Draw(image.Pt(900, 700), 1)
	for i := range c.surf.Controls {
		path := knobTurnPath(c, i)
		if path == nil {
			continue
		}
		at := path[1]
		c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Action: glterm.Move})
		title := c.pageTitleAt(at)
		if title == "" {
			continue
		}
		if got := c.statusText(); !strings.Contains(got, title) {
			t.Fatalf("over %s the status line says %q, not its title %q", c.surf.Controls[i].ID, got, title)
		}
		return
	}
	t.Fatal("no knob in view has a title")
}

// A matrix's pin is as wide as a knob's cap and is flat all the same.
func TestAPinIsNotShadedAsACap(t *testing.T) {
	dark, body, fine := 0x141a21, pageKnobBody, 0x484848
	for _, c := range []struct {
		name string
		it   rackpic.Item
		want bool
	}{
		{"a pin", rackpic.Item{Round: 1, W: 19, H: 19, Fill: &dark, Mark: "btn mxpin-0-0"}, false},
		{"a fine cap", rackpic.Item{Round: 1, W: 19, H: 19, Fill: &fine, Mark: "fine"}, true},
		{"a small knob", rackpic.Item{Round: 1, W: 18, H: 18, Fill: &body}, true},
		{"a lamp", rackpic.Item{Round: 1, W: 8, H: 8, Fill: &body}, false},
	} {
		if got := pageShaded(&c.it); got != c.want {
			t.Errorf("%s: shaded %v, want %v", c.name, got, c.want)
		}
	}
}
