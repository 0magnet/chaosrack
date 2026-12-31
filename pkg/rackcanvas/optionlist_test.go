package rackcanvas

import (
	"image"
	"math"
	"slices"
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

// knob is the middle of the MODEL cell's large knob in the image, and its radius.
func (b *fingerBench) knob() (x, y, r float64) {
	i, _ := b.c.surf.Index(modelSelector)
	k, ok := b.c.selectorKnobOf(i)
	if !ok {
		b.Fatalf("%s has no knob", modelSelector)
	}
	at := b.c.pageToDevice(k.x, k.y, 0, 0).Min
	return float64(at.X), float64(at.Y), k.r * b.c.scale
}

// cell is where the MODEL cell's displays are, its small knob's middle, and a
// place on its name.
func (b *fingerBench) cell() (upper, lower image.Rectangle, small, name [2]float64) {
	i, _ := b.c.surf.Index(modelSelector)
	upper, lower = b.c.headedDisplays(i)
	if upper.Empty() || lower.Empty() {
		b.Fatalf("the MODEL cell's displays are at %v and %v", upper, lower)
	}
	box := b.c.surf.Picture.Ctls[modelSelector]
	for _, it := range b.c.surf.Picture.Items {
		if it != nil && it.Mark == "stepknob" && itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
			at := b.c.pageToDevice(it.X, it.Y, it.W, it.H)
			small = middleOf(at)
		}
	}
	if small == [2]float64{} {
		b.Fatal("the MODEL cell has no small knob")
	}
	_, y, _ := b.knob()
	return upper, lower, small, [2]float64{float64(upper.Min.X) - 8*b.c.scale, y}
}

func middleOf(r image.Rectangle) [2]float64 {
	return [2]float64{float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y) / 2}
}

// listAll opens the list of every model, from the cell's name.
func (b *fingerBench) listAll() {
	b.Helper()
	_, _, _, name := b.cell()
	b.tap(name[0], name[1])
	if b.c.list == nil {
		b.Fatal("a tap on the cell's name opened no list")
	}
}

// listed is what the open list's rows say, its headings under a #.
func (b *fingerBench) listed() (rows []string) {
	for _, r := range b.c.list.rows {
		if r.option < 0 {
			r.text = "#" + r.text
		}
		rows = append(rows, r.text)
	}
	return rows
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

// A tap on the upper display lists the categories, and one on a knob or the lower display
// every model under its category.
func TestATapOnTheModelCellOpensItsLists(t *testing.T) {
	b := fingerBenchNew(t)
	was := b.value()
	x, y, r := b.knob()
	upper, lower, small, _ := b.cell()
	up, low := middleOf(upper), middleOf(lower)
	categories, models := []string{"off", "Classics", "Sprott"}, []string{"off", "#CLASSICS", "Lorenz"}
	for name, p := range map[string]struct {
		at    [2]float64
		first []string
	}{
		"the middle":                  {[2]float64{x, y}, models},
		"the edge":                    {[2]float64{x + r - 2, y}, models},
		"the upper display":           {up, categories},
		"just under it":               {[2]float64{up[0], float64(upper.Max.Y) + 2}, categories},
		"the small knob":              {small, models},
		"beside the small knob":       {[2]float64{small[0] - 3, small[1] - 7}, models},
		"the lower display":           {low, models},
		"just over the lower display": {[2]float64{low[0], float64(lower.Min.Y) - 4}, models},
	} {
		b.tap(p.at[0], p.at[1])
		if b.c.list == nil {
			t.Fatalf("a tap on %s opened no list", name)
		}
		if got := b.value(); got != was {
			t.Fatalf("a tap on %s chose %s", name, got)
		}
		if got := b.listed()[:3]; !slices.Equal(got, p.first) {
			t.Errorf("a tap on %s lists %v, want %v", name, got, p.first)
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

func TestAModelIsChosenFromTheLists(t *testing.T) {
	b := fingerBenchNew(t)
	upper, lower, _, _ := b.cell()
	up, low := middleOf(upper), middleOf(lower)
	b.tap(up[0], up[1])
	k := b.c.list.rows[slices.Index(b.listed(), "Maps")].option
	px, py := b.rowAt(k)
	b.tap(px, py)
	if b.c.list != nil || b.value() != "henon" {
		t.Fatalf("a tap on Maps chose %s", b.value())
	}
	b.tap(low[0], low[1])
	k = b.c.list.rows[slices.Index(b.listed(), "Clifford")].option
	px, py = b.rowAt(k)
	b.tap(px, py)
	if b.c.list != nil || b.value() != "clifford" {
		t.Fatalf("a tap on Clifford chose %s", b.value())
	}
	heads := 0
	b.listAll()
	for _, r := range b.c.list.rows {
		if r.option < 0 {
			heads++
		}
	}
	if want := len(headingStarts(b.c.optionHeadings(modelSelector))) - 1; heads != want { // less OFF's
		t.Errorf("the list has %d headings, want the %d categories", heads, want)
	}
}

func TestAFingerScrollsTheListAndThrowsIt(t *testing.T) {
	b := fingerBenchNew(t)
	b.listAll()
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
	b.listAll()
	k := b.option()
	at := b.c.offset
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyDown})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyDown})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyUp})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	if got := b.option(); got != k+1 || b.c.list != nil {
		t.Fatalf("the keys took option %d to %d", k, got)
	}
	b.listAll()
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEnd})
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	if got := b.option(); got != k+1 || b.c.list != nil || b.c.offset != at {
		t.Fatal("Escape did not leave things as they were")
	}
}

// The large knob turned a set angle goes a set number of models, on into the next
// category, and the small one a model every 12 pixels down. The cell names each, and the model is
// taken up once the finger rests.
func TestAFingerTurnsTheModelKnobs(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, r := b.knob()
	_, _, small, _ := b.cell()
	k, was := b.option(), b.value()
	i, _ := b.c.surf.Index(modelSelector)

	b.finger(glterm.Press, small[0], small[1])
	b.finger(glterm.Move, small[0], small[1]+40)
	want := b.c.surf.Controls[i].Options[k+3]
	if got := b.c.drag.finger.value; got != want {
		t.Fatalf("40 pixels down stand at %s, want %s", got, want)
	}
	if b.value() != was {
		t.Fatal("the model changed while the finger turned")
	}
	b.at = b.at.Add(time.Second)
	b.draw()
	if b.value() != want {
		t.Fatal("the model did not follow the finger at rest")
	}
	b.finger(glterm.Move, small[0], small[1]+15)
	b.finger(glterm.Release, small[0], small[1]+15)
	if got := b.option(); got != k+2 || b.c.list != nil {
		t.Fatalf("back up it went %d options, want 2", got-k)
	}

	headings := b.c.optionHeadings(modelSelector)
	b.c.set(i, b.c.surf.Controls[i].Options[headingStarts(headings)[2]-2])
	b.draw()
	from := b.option()
	b.finger(glterm.Press, x+r-1, y)
	detent := b.c.drag.finger.detent
	b.turn(x, y, r-1, 0, 2.4*detent)
	// Off the knob and on.
	b.turn(x, y, 90, 2.4*detent, 3.4*detent)
	b.finger(glterm.Release, x, y+90)
	if got := b.option(); got != from+3 || headings[got] == headings[from] {
		t.Fatalf("three detents of %v went %d models, from %s to %s", detent, got-from, headings[from], headings[got])
	}
	b.draw()
	b.finger(glterm.Press, x+r-1, y)
	b.turn(x, y, r-1, 0, -3.4*detent)
	b.finger(glterm.Release, x, y+r)
	if got := b.option(); got != from {
		t.Fatalf("three back went %d models", got-from-3)
	}
}

// A mouse turns the models by the large knob, 24 a turn, and the categories by its cap,
// with a drag and with the wheel. The cell names what it passes, which is taken up at rest.
func TestAMouseTurnsTheModelsAndTheCategories(t *testing.T) {
	b := fingerBenchNew(t)
	x, y, r := b.knob()
	i, _ := b.c.surf.Index(modelSelector)
	headings := b.c.optionHeadings(modelSelector)
	starts := headingStarts(headings)
	capped := b.c.knobCapRadius(i) * b.c.scale
	if capped < 3 || capped > r/2 {
		t.Fatalf("the cap is %v pixels on a knob of %v", capped, r)
	}
	turn := func(at, deg float64) {
		b.mouse(glterm.Press, x+at, y)
		for a := 0.0; a <= deg; a += 3 {
			s, c := math.Sincos(a * math.Pi / 180)
			b.mouse(glterm.Move, x+r*c, y+r*s)
		}
		b.draw()
	}
	k, was := b.option(), b.value()
	turn(r-2, 3.4*360/24)
	if got, want := b.c.drag.held.value, b.c.surf.Controls[i].Options[k+3]; got != want || b.value() != was {
		t.Fatalf("the knob stands at %s, want %s, and %s plays", got, want, b.value())
	}
	b.mouse(glterm.Release, x, y)
	if b.option() != k+3 {
		t.Fatalf("the knob let go went %d models, want 3", b.option()-k)
	}
	b.draw()
	turn(0, 2.6*360/float64(len(starts))) // the way out from the middle turns nothing
	b.at = b.at.Add(time.Second)
	b.draw()
	h := slices.Index(starts, slices.Index(headings, headings[k]))
	if got := b.option(); got != starts[h+2] {
		t.Fatalf("the cap went to %s, want %s", headings[got], headings[starts[h+2]])
	}
	b.mouse(glterm.Release, x, y)

	for _, w := range []struct {
		at   float64
		want int
	}{{r - 2, b.option() + 1}, {0, starts[h+3]}} {
		b.draw()
		b.c.Pointer(glterm.MouseEvent{X: float32(x + w.at), Y: float32(y), Button: glterm.WheelDown, Action: glterm.Press})
		if b.option() != w.want {
			t.Errorf("a notch %v from the middle went to option %d, want %d", w.at, b.option(), w.want)
		}
	}
}

// A second finger drops the first one's turn, and the cell shows the model
// that plays again.
func TestAPinchDropsATurn(t *testing.T) {
	b := fingerBenchNew(t)
	_, _, small, _ := b.cell()
	i, _ := b.c.surf.Index(modelSelector)
	was := b.value()
	name := func() string {
		b.draw()
		return cellDisplay(b.c, i)
	}
	shown := name()
	b.finger(glterm.Press, small[0], small[1])
	b.finger(glterm.Move, small[0], small[1]+40)
	if name() == shown {
		t.Fatal("the display does not name what the turn stands at")
	}
	b.c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: float32(small[0]), Y: float32(small[1]), Dist: 50})
	if b.value() != was || name() != shown {
		t.Errorf("after the pinch: %s, %q; was %s, %q", b.value(), name(), was, shown)
	}
}

// cellDisplay is what selector i's display says.
func cellDisplay(c *Canvas, i int) string {
	_, ro := c.headedDisplays(i)
	for _, it := range c.surf.Picture.Items {
		if it != nil && it.Text != "" && c.pageToDevice(it.X, it.Y, it.W, it.H) == ro {
			return it.Text
		}
	}
	return ""
}

// A mouse opens a list on a display alone. A click on a knob does nothing, as on
// the page's.
func TestAMouseOpensTheListOnTheDisplay(t *testing.T) {
	b := fingerBenchNew(t)
	upper, lower, small, _ := b.cell()
	click := func(at [2]float64) {
		b.mouse(glterm.Press, at[0], at[1])
		b.mouse(glterm.Release, at[0], at[1])
	}
	for _, r := range []image.Rectangle{upper, lower} {
		click(middleOf(r))
		if b.c.list == nil {
			t.Fatal("a click on the display opened no list")
		}
		b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
		b.draw()
	}
	was := b.option()
	x, y, _ := b.knob()
	for _, at := range [][2]float64{small, {x, y}} {
		click(at)
		if b.c.list != nil || b.option() != was {
			t.Fatalf("a click on the knob at %v did something", at)
		}
	}
	b.draw()
	k := b.option()
	b.c.Pointer(glterm.MouseEvent{X: float32(small[0]), Y: float32(small[1]), Button: glterm.WheelDown, Action: glterm.Press})
	if b.option() != k+1 {
		t.Fatalf("a notch on the small knob went %d models", b.option()-k)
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
	x, y, _ := b.knob()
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
