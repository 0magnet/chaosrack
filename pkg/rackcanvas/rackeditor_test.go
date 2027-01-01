package rackcanvas

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackedit"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

var editorBenchSize = image.Pt(1500, 900)

// editorBench is a rack in the window, and a hand on it.
type editorBench struct {
	*testing.T
	c *Canvas
	r *rackhost.Rack
}

func editorBenchNew(t *testing.T) *editorBench {
	t.Helper()
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	surf, err := controlsurface.New(r)
	if err != nil {
		t.Fatal(err)
	}
	b := &editorBench{t, New(surf, false), r}
	b.draw()
	return b
}

func (b *editorBench) draw() {
	b.Helper()
	if _, err := b.c.surf.Refresh(); err != nil {
		b.Fatal(err)
	}
	b.c.Draw(editorBenchSize, 1)
}

func (b *editorBench) mouse(p image.Point, button glterm.Button, action glterm.Action) {
	b.c.Pointer(glterm.MouseEvent{X: float32(p.X), Y: float32(p.Y), Button: button, Action: action})
	b.draw()
}

func (b *editorBench) click(p image.Point, button glterm.Button) {
	b.mouse(p, button, glterm.Press)
	b.mouse(p, button, glterm.Release)
}

// press clicks the editor's button, or the menu's entry, that does what to key.
func (b *editorBench) press(what, key string) {
	b.Helper()
	var buttons []editorButtonAt
	if m := b.c.menu; m != nil {
		for _, e := range m.entries {
			buttons = append(buttons, e.editorButtonAt)
		}
	} else {
		buttons = b.c.editor.buttons
	}
	i := slices.IndexFunc(buttons, func(o editorButtonAt) bool { return o.what == what && o.key == key })
	if i < 0 {
		b.Fatalf("there is no button that does %q to %q", what, key)
	}
	r := buttons[i].rect
	b.click(r.Min.Add(r.Max).Div(2), glterm.ButtonLeft)
}

func (b *editorBench) shown() (keys []string) {
	st := b.r.RackEdit(rackedit.Look, "", "")
	for _, bay := range st.Shown() {
		keys = append(keys, bay.Key)
	}
	return keys
}

// keep writes the picture where RACK_EDITOR_PICTURES says, for a person to look at.
func (b *editorBench) keep(name string) {
	dir := os.Getenv("RACK_EDITOR_PICTURES")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name)) //nolint:gosec // the tester's own folder
	if err != nil {
		b.Fatal(err)
	}
	if err := png.Encode(f, b.c.Image); err != nil {
		b.Fatal(err)
	}
	if err := f.Close(); err != nil {
		b.Fatal(err)
	}
}

// The right button opens the menu, that the view, and in it a hand puts bays in order, puts
// one away and gets it back, keeps the setup, and goes back to the rack as it is made.
func TestTheRackIsEditedInTheWindow(t *testing.T) {
	b := editorBenchNew(t)
	made := b.shown()
	b.click(image.Pt(700, 300), glterm.ButtonRight)
	if b.c.menu == nil {
		t.Fatal("the right button opens no menu")
	}
	b.keep("menu.png")
	b.press(rackedit.Open, "")
	e := b.c.editor
	if e == nil || b.c.menu != nil {
		t.Fatal("the menu's first entry opens no editor")
	}
	for range len(e.state.Bays) + 2 {
		b.draw()
	}
	if b.c.editorWaits() {
		t.Error("the bays are not all painted")
	}
	b.keep("view.png")
	if e.area.Dx() > editorBenchSize.X/3 {
		t.Errorf("the editor is %v, no small window", e.area)
	}
	for i := range made {
		r := e.tiles[i].pic
		if !r.In(e.view) {
			t.Errorf("bay %s at %v is not in view", e.tiles[i].bay.Key, r)
		}
		if i > 0 && (r.Min.X != e.tiles[i-1].pic.Min.X || r.Min.Y != e.tiles[i-1].pic.Max.Y+1) {
			t.Errorf("bay %s at %v does not stand under the one before", e.tiles[i].bay.Key, r)
		}
	}

	// The fifth bay is carried before the second.
	from, to := e.tileOf(made[4]).caption, e.tileOf(made[1]).rect
	at := image.Pt(from.Min.X+30, from.Min.Y+8)
	b.mouse(at, glterm.ButtonLeft, glterm.Press)
	b.mouse(image.Pt(to.Min.X+60, to.Min.Y+8), glterm.ButtonLeft, glterm.Move)
	b.keep("carried.png")
	b.mouse(image.Pt(to.Min.X+60, to.Min.Y+8), glterm.ButtonLeft, glterm.Release)
	want := slices.Insert(slices.Delete(slices.Clone(made), 4, 5), 1, made[4])
	if got := b.shown(); !slices.Equal(got, want) {
		t.Fatalf("the bays stand as %v, want %v", got, want)
	}

	// A bay pressed and let go has the rack behind show it.
	was := b.c.offset
	last := e.tileOf(made[len(made)-1]).pic
	b.click(last.Min.Add(image.Pt(20, 20)), glterm.ButtonLeft)
	if b.c.offset == was {
		t.Error("the rack does not go to the bay that is pressed")
	}

	b.press(rackedit.Away, made[2])
	if slices.Contains(b.shown(), made[2]) {
		t.Errorf("%s is still on the rack", made[2])
	}
	b.click(e.field.Min.Add(image.Pt(9, 9)), glterm.ButtonLeft)
	for _, r := range "two words" {
		b.c.Key(glterm.KeyEvent{Rune: r})
	}
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	b.draw()
	b.keep("away.png")
	kept := b.shown()
	b.press(rackedit.Standard, "")
	if got := b.shown(); !slices.Equal(got, made) {
		t.Errorf("the standard rack is %v, want %v", got, made)
	}
	b.press(rackedit.Load, "two words")
	if got := b.shown(); !slices.Equal(got, kept) {
		t.Errorf("the setup is %v, want %v", got, kept)
	}
	b.mouse(e.view.Min.Add(image.Pt(20, 20)), glterm.WheelDown, glterm.Press) // to the bays that are away
	b.press(rackedit.Back, made[2])
	if got := b.shown(); len(got) != len(made) {
		t.Errorf("with the bay back there are %d, want %d", len(got), len(made))
	}
	b.press(rackedit.Undo, "")
	if got := b.shown(); !slices.Equal(got, made) {
		t.Errorf("undone it is %v, want %v", got, made)
	}
	b.press(editorDone, "")
	if b.c.editor != nil {
		t.Error("DONE leaves the view open")
	}
	b.keep("after.png")
}

// The menu puts the bay under the pointer away, and goes at a press beside it.
func TestTheRackMenuIsOfTheBayUnderIt(t *testing.T) {
	b := editorBenchNew(t)
	made := b.shown()
	b.click(image.Pt(700, 300), glterm.ButtonRight)
	key := b.c.menu.entries[1].key
	b.press(rackedit.Away, key)
	if b.c.menu != nil || slices.Contains(b.shown(), key) || len(b.shown()) != len(made)-1 {
		t.Errorf("bay %q is not put away by the menu", key)
	}
	b.click(image.Pt(700, 300), glterm.ButtonRight)
	b.click(image.Pt(20, 880), glterm.ButtonLeft)
	if b.c.menu != nil {
		t.Error("a press beside the menu leaves it")
	}
	b.click(image.Pt(700, 300), glterm.ButtonRight)
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	if b.c.menu != nil {
		t.Error("Escape leaves the menu")
	}
}

// A finger that rests on bare panel gets the menu, and one that moves does not.
func TestARestingFingerOpensTheRackMenu(t *testing.T) {
	for _, moves := range []bool{false, true} {
		b := editorBenchNew(t)
		now := time.Unix(1000, 0)
		b.c.now = func() time.Time { return now }
		var at image.Point
		for y := 4; y < 800 && at == (image.Point{}); y++ { // some bare panel
			b.c.Pointer(glterm.MouseEvent{X: 400, Y: float32(y), Button: glterm.ButtonLeft, Action: glterm.Press, Mods: ModFinger})
			if b.c.menuHolds() {
				at = image.Pt(400, y)
				break
			}
			b.c.Pointer(glterm.MouseEvent{X: 400, Y: float32(y), Button: glterm.ButtonLeft, Action: glterm.Release, Mods: ModFinger})
		}
		if at == (image.Point{}) {
			t.Fatal("no bare panel")
		}
		if moves {
			b.c.Pointer(glterm.MouseEvent{X: 400, Y: float32(at.Y + 30), Button: glterm.ButtonLeft, Action: glterm.Move, Mods: ModFinger})
		}
		now = now.Add(menuHold + time.Millisecond)
		b.draw()
		if open := b.c.menu != nil; open == moves {
			t.Errorf("with a finger that moves %v the menu is open %v", moves, open)
		}
	}
}

// With the editor open the rack beside it goes on being a rack, and the editor can be
// carried and sized.
func TestTheRackBesideTheEditorIsInReach(t *testing.T) {
	b := editorBenchNew(t)
	if !b.c.RackEditorOpen() {
		t.Fatal("no editor")
	}
	b.draw()
	e, at := b.c.editor, b.c.offset
	b.mouse(image.Pt(300, 500), glterm.WheelDown, glterm.Press)
	if b.c.offset == at || e.scroll != 0 {
		t.Errorf("the wheel on the rack scrolls it to %v, and the editor to %d", b.c.offset, e.scroll)
	}
	b.click(image.Pt(300, 500), glterm.ButtonRight)
	if b.c.menu == nil || b.c.editor != e {
		t.Error("the right button on the rack opens no menu beside the editor")
	}
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	if b.c.menu != nil || b.c.editor != e {
		t.Error("Escape closes more than the menu")
	}

	drag := func(from, by image.Point) image.Rectangle {
		b.mouse(from, glterm.ButtonLeft, glterm.Press)
		b.mouse(from.Add(by), glterm.ButtonLeft, glterm.Move)
		b.mouse(from.Add(by), glterm.ButtonLeft, glterm.Release)
		return e.area
	}
	was := e.area
	if got := drag(was.Min.Add(image.Pt(60, 8)), image.Pt(-200, 10)); got != was.Add(image.Pt(-200, 10)) {
		t.Errorf("carried by its title it is at %v, was at %v", got, was)
	}
	was = e.area
	if got := drag(was.Max.Sub(image.Pt(3, 3)), image.Pt(40, -50)); got.Size() != was.Size().Add(image.Pt(40, -50)) || got.Min != was.Min {
		t.Errorf("sized by its corner it is %v, was %v", got, was)
	}
	b.keep("sized.png")
}
