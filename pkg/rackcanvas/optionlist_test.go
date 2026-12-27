package rackcanvas

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/0magnet/progterm/glterm"
)

const modelSelector = "bay-visual-0-sel-all"

// fingerBench is a page canvas under a finger, with a clock of its own.
type fingerBench struct {
	*testing.T
	c    *Canvas
	size image.Point
	at   time.Time
}

// fingerBenchNew is the panel in a window as wide as a tablet's.
func fingerBenchNew(t *testing.T) *fingerBench {
	c := canvasLookNew(t, true)
	b := &fingerBench{T: t, c: c, size: image.Pt(1024, 700), at: time.Unix(1000, 0)}
	c.now = func() time.Time { return b.at }
	b.draw()
	return b
}

func (b *fingerBench) draw() {
	b.Helper()
	if _, err := b.c.surf.Refresh(); err != nil {
		b.Fatal(err)
	}
	b.c.Draw(b.size, 1)
}

func (b *fingerBench) finger(a glterm.Action, x, y float64) {
	b.c.Pointer(glterm.MouseEvent{X: float32(x), Y: float32(y), Button: glterm.ButtonLeft, Action: a, Mods: ModFinger})
}

func (b *fingerBench) mouse(a glterm.Action, x, y float64) {
	b.c.Pointer(glterm.MouseEvent{X: float32(x), Y: float32(y), Button: glterm.ButtonLeft, Action: a})
}

// tap is a finger down at x, y and up again, wandering on the way.
func (b *fingerBench) tap(x, y float64) {
	b.finger(glterm.Press, x, y)
	for _, d := range [][2]float64{{4, 0}, {3, 4}, {-3, 3}, {0, -4}} {
		b.finger(glterm.Move, x+d[0], y+d[1])
	}
	b.finger(glterm.Release, x+2, y-2)
	b.at = b.at.Add(time.Second)
	b.draw()
}

func (b *fingerBench) value() string {
	i, ok := b.c.surf.Index(modelSelector)
	if !ok {
		b.Fatalf("no control %s", modelSelector)
	}
	return b.c.surf.Controls[i].Value
}

// knob is the middle of the MODEL knob in the image, and its rings.
func (b *fingerBench) knob() (x, y, inner, outer float64) {
	i, _ := b.c.surf.Index(modelSelector)
	k, ok := b.c.selectorKnobOf(i)
	if !ok {
		b.Fatalf("%s has no knob", modelSelector)
	}
	at := b.c.pageToDevice(k.x, k.y, 0, 0).Min
	return float64(at.X), float64(at.Y), k.inner * b.c.scale, k.outer * b.c.scale
}

// turn takes the finger round x, y at radius r from one bearing to another.
func (b *fingerBench) turn(x, y, r, from, to float64) {
	step := 3.0
	if to < from {
		step = -3
	}
	for a := from; (to-a)*step >= 0; a += step {
		s, c := math.Sincos(a * math.Pi / 180)
		b.finger(glterm.Move, x+r*c, y+r*s)
	}
}

func (b *fingerBench) option() int {
	i, _ := b.c.surf.Index(modelSelector)
	for k, o := range b.c.surf.Controls[i].Options {
		if o == b.c.surf.Controls[i].Value {
			return k
		}
	}
	return -1
}

// rowAt is where option k's row is in the image, or the list's middle.
func (b *fingerBench) rowAt(k int) (float64, float64) {
	l := b.c.list
	b.c.listReveal(k, true)
	for _, r := range l.rows {
		if r.option == k {
			return float64(l.rect.Min.X + l.rect.Dx()/2), float64(l.rect.Min.Y+1+r.y+r.h/2) - math.Floor(l.scroll)
		}
	}
	b.Fatalf("no row for option %d", k)
	return 0, 0
}

func TestATapOnTheModelKnobOpensItsList(t *testing.T) {
	b := fingerBenchNew(t)
	was := b.value()
	x, y, inner, outer := b.knob()
	i, _ := b.c.surf.Index(modelSelector)
	ro := b.c.selectorReadout(i)
	if ro.Empty() {
		t.Fatal("the MODEL cell has no display")
	}
	for name, p := range map[string][2]float64{
		"the middle": {x, y}, "the inner ring": {x + inner - 2, y}, "the outer ring": {x, y - outer + 1},
		"the display": {float64(ro.Min.X+ro.Max.X) / 2, float64(ro.Min.Y+ro.Max.Y) / 2},
	} {
		b.tap(p[0], p[1])
		if b.c.list == nil {
			t.Fatalf("a tap on %s opened no list", name)
		}
		if got := b.value(); got != was {
			t.Fatalf("a tap on %s chose %s", name, got)
		}
		if row := b.c.list.rows[len(b.c.list.rows)-1]; row.h != 44 {
			t.Fatalf("a row is %d pixels tall", row.h)
		}
		if !b.c.list.rect.In(b.c.rack) {
			t.Fatalf("the list %v is not on the panel %v", b.c.list.rect, b.c.rack)
		}
		b.tap(float64(b.c.list.rect.Max.X)+20, y)
		if b.c.list != nil || b.value() != was {
			t.Fatal("a tap outside did not just close the list")
		}
	}
}

func TestAModelIsChosenFromTheList(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, _, _ := b.knob()
	b.tap(x, y)
	i, _ := b.c.surf.Index(modelSelector)
	k := 2
	want := b.c.surf.Controls[i].Options[k]
	px, py := b.rowAt(k)
	b.tap(px, py)
	if b.c.list != nil || b.value() != want {
		t.Fatalf("a tap on %s's row chose %s", want, b.value())
	}
	heads := 0
	b.tap(x, y)
	for _, r := range b.c.list.rows {
		if r.option < 0 {
			heads++
		}
	}
	if heads != 10 {
		t.Errorf("the list has %d headings, want the 10 categories", heads)
	}
}

func TestAFingerScrollsTheListAndThrowsIt(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, _, _ := b.knob()
	b.tap(x, y)
	was, l := b.value(), b.c.list
	cx, cy := float64(l.rect.Min.X+40), float64(l.rect.Max.Y-60)
	from := l.scroll
	b.finger(glterm.Press, cx, cy)
	for d := 10.0; d <= 200; d += 10 {
		b.at = b.at.Add(10 * time.Millisecond)
		b.finger(glterm.Move, cx, cy-d)
	}
	b.finger(glterm.Release, cx, cy-200)
	if got := l.scroll - from; math.Abs(got-200) > 1 {
		t.Fatalf("200 pixels of finger scrolled the list %v", got)
	}
	if !b.c.Moving() {
		t.Fatal("the list stopped with the finger")
	}
	let := l.scroll
	for n := 0; b.c.Moving(); n++ {
		if n > 1000 {
			t.Fatal("the list never comes to rest")
		}
		b.at = b.at.Add(16 * time.Millisecond)
		b.c.Draw(b.size, 1)
	}
	if l.scroll < let+100 {
		t.Errorf("thrown, the list went on %v pixels", l.scroll-let)
	}
	if b.c.list == nil || b.value() != was {
		t.Error("scrolling chose something")
	}
}

func TestTheListTakesTheKeys(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, _, _ := b.knob()
	b.tap(x, y)
	k := b.option()
	at := b.c.offset
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyDown})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyDown})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyUp})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	if got := b.option(); got != k+1 || b.c.list != nil {
		t.Fatalf("the keys took option %d to %d", k, got)
	}
	b.tap(x, y)
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEnd})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	if got := b.option(); got != k+1 || b.c.list != nil || b.c.offset != at {
		t.Fatal("Escape did not leave things as they were")
	}
}

// Each ring turned a set angle goes a set number of steps, the cell naming
// each, and the model is taken up once the finger rests.
func TestAFingerTurnsTheModelKnob(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, inner, outer := b.knob()
	k, was := b.option(), b.value()
	i, _ := b.c.surf.Index(modelSelector)

	b.finger(glterm.Press, x+inner-1, y)
	detent := b.c.drag.finger.detent
	b.turn(x, y, inner-1, 0, 3.5*detent)
	want := b.c.surf.Controls[i].Options[k+3]
	if got := b.c.drag.finger.value; got != want {
		t.Fatalf("three detents of %v stand at %s, want %s", detent, got, want)
	}
	if b.value() != was {
		t.Fatal("the model changed while the finger turned")
	}
	b.at = b.at.Add(time.Second)
	b.draw()
	if b.value() != want {
		t.Fatal("the model did not follow the finger at rest")
	}
	// Off the knob and on.
	b.finger(glterm.Move, x+90*math.Cos(3.5*detent*math.Pi/180), y+90*math.Sin(3.5*detent*math.Pi/180))
	b.turn(x, y, 90, 3.5*detent, 5.5*detent)
	b.finger(glterm.Release, x, y+90)
	if got := b.option(); got != k+5 {
		t.Fatalf("a turn off the knob went %d options, want 5", got-k)
	}

	headings := b.c.optionHeadings(modelSelector)
	b.draw()
	h := headings[b.option()]
	b.finger(glterm.Press, x+outer, y)
	b.turn(x, y, outer, 0, 1.4*b.c.drag.finger.detent)
	b.finger(glterm.Release, x, y+outer)
	k = b.option()
	if headings[k] == h || headings[k-1] != h {
		t.Fatalf("a step of the outer ring from %s went to %s", h, headings[k])
	}
	b.draw()
	b.finger(glterm.Press, x+outer, y)
	b.turn(x, y, outer, 0, -1.4*b.c.drag.finger.detent)
	b.finger(glterm.Release, x, y+outer)
	if got := headings[b.option()]; got != h {
		t.Fatalf("a step back went to %s, want %s", got, h)
	}
}

// A second finger drops the first one's turn, and the cell shows the model
// that plays again.
func TestAPinchDropsATurn(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, inner, _ := b.knob()
	i, _ := b.c.surf.Index(modelSelector)
	was := b.value()
	name := func() string {
		b.draw()
		return cellDisplay(b.c, i)
	}
	shown := name()
	b.finger(glterm.Press, x+inner-1, y)
	b.turn(x, y, inner-1, 0, 100)
	if name() == shown {
		t.Fatal("the display does not name what the turn stands at")
	}
	b.c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: float32(x), Y: float32(y), Dist: 50})
	if b.value() != was || name() != shown {
		t.Errorf("after the pinch: %s, %q; was %s, %q", b.value(), name(), was, shown)
	}
}

// cellDisplay is what selector i's display says.
func cellDisplay(c *Canvas, i int) string {
	ro := c.selectorReadout(i)
	for _, it := range c.surf.Picture.Items {
		if it != nil && it.Text != "" && c.pageToDevice(it.X, it.Y, it.W, it.H) == ro {
			return it.Text
		}
	}
	return ""
}

// A mouse opens the list on the display alone, and on the knob steps as ever.
func TestAMouseOpensTheListOnTheDisplay(t *testing.T) {
	b := fingerBenchNew(t)
	i, _ := b.c.surf.Index(modelSelector)
	ro := b.c.selectorReadout(i)
	x, y := float64(ro.Min.X+ro.Max.X)/2, float64(ro.Min.Y+ro.Max.Y)/2
	b.mouse(glterm.Press, x, y)
	b.mouse(glterm.Release, x, y)
	if b.c.list == nil {
		t.Fatal("a click on the display opened no list")
	}
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	b.draw()
	k := b.option()
	x, y, _, _ = b.knob()
	b.mouse(glterm.Press, x, y)
	b.mouse(glterm.Release, x, y)
	if b.c.list != nil || b.option() != k+1 {
		t.Fatal("a click on the knob did not step it")
	}
}

// Every selector with a display on the panel has one a finger can open.
func TestEverySelectorsDisplayIsFound(t *testing.T) {
	b := fingerBenchNew(t)
	found, bare := 0, []string{}
	for i := range b.c.surf.Controls {
		ctl := &b.c.surf.Controls[i]
		if _, ok := b.c.surf.Picture.Ctls[ctl.ID]; !ok || !ctl.IsSelect {
			continue
		}
		if b.c.selectorReadout(i).Empty() {
			bare = append(bare, ctl.ID)
			continue
		}
		found++
	}
	t.Logf("%d displays; without one: %v", found, bare)
	if found < 40 {
		t.Errorf("only %d selectors have a display", found)
	}
}

// The panel under a closed list is what it was before.
func TestAClosedListLeavesThePanel(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, _, _ := b.knob()
	b.tap(x, y)
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	b.c.pointerOver, b.c.hover, b.c.hoverControl = false, -1, -1
	b.draw()
	got := append([]byte(nil), b.c.Image.Pix...)
	b.c.drawnView = viewKey{}
	b.c.Draw(b.size, 1) // not b.draw, which reads the live displays again
	for i := range got {
		if got[i] != b.c.Image.Pix[i] {
			t.Fatalf("pixel %d,%d differs", i/4%b.size.X, i/4/b.size.X)
		}
	}
}

// The second of two quick taps on the display neither chooses nor closes.
func TestAQuickSecondTapChoosesNothing(t *testing.T) {
	b := fingerBenchNew(t)
	i, _ := b.c.surf.Index(modelSelector)
	ro, was := b.c.selectorReadout(i), b.value()
	x, y := float64(ro.Min.X+ro.Max.X)/2, float64(ro.Min.Y+ro.Max.Y)/2
	for range 2 {
		b.finger(glterm.Press, x, y)
		b.finger(glterm.Release, x, y)
		b.at = b.at.Add(120 * time.Millisecond)
	}
	if b.c.list == nil || b.value() != was {
		t.Errorf("two quick taps left %s, list open: %t", b.value(), b.c.list != nil)
	}
}
