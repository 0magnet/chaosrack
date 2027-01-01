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

// press clicks the view's button that does what to key.
func (b *editorBench) press(what, key string) {
	b.Helper()
	e := b.c.editor
	i := slices.IndexFunc(e.buttons, func(o editorButtonAt) bool { return o.what == what && o.key == key })
	if i < 0 {
		b.Fatalf("there is no button that does %q to %q", what, key)
	}
	r := e.buttons[i].rect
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
	if b.c.editor == nil || !b.c.editor.menu {
		t.Fatal("the right button opens no menu")
	}
	b.keep("menu.png")
	b.press(rackedit.Open, "")
	e := b.c.editor
	if e == nil || e.menu {
		t.Fatal("the menu's first entry opens no view")
	}
	for range len(e.state.Bays) + 2 {
		b.draw()
	}
	if b.c.editorWaits() {
		t.Error("the bays are not all painted")
	}
	b.keep("view.png")
	for i := range e.tiles {
		if !e.tiles[i].rect.In(e.area) {
			t.Errorf("bay %s at %v is not in view", e.tiles[i].bay.Key, e.tiles[i].rect)
		}
	}

	// The fifth bay is carried before the second.
	from, to := e.tileOf(made[4]).caption, e.tileOf(made[1]).rect
	at := image.Pt(from.Min.X+30, from.Min.Y+8)
	b.mouse(at, glterm.ButtonLeft, glterm.Press)
	b.mouse(image.Pt(to.Min.X+60, to.Min.Y+20), glterm.ButtonLeft, glterm.Move)
	b.keep("carried.png")
	b.mouse(image.Pt(to.Min.X+60, to.Min.Y+20), glterm.ButtonLeft, glterm.Release)
	want := slices.Insert(slices.Delete(slices.Clone(made), 4, 5), 1, made[4])
	if got := b.shown(); !slices.Equal(got, want) {
		t.Fatalf("the bays stand as %v, want %v", got, want)
	}

	b.press(rackedit.Away, made[2])
	if slices.Contains(b.shown(), made[2]) {
		t.Errorf("%s is still on the rack", made[2])
	}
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
	key := b.c.editor.bay
	b.press(rackedit.Away, key)
	if b.c.editor != nil || slices.Contains(b.shown(), key) || len(b.shown()) != len(made)-1 {
		t.Errorf("bay %q is not put away by the menu", key)
	}
	b.click(image.Pt(700, 300), glterm.ButtonRight)
	b.click(image.Pt(20, 880), glterm.ButtonLeft)
	if b.c.editor != nil {
		t.Error("a press beside the menu leaves it")
	}
	b.click(image.Pt(700, 300), glterm.ButtonRight)
	b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	if b.c.editor != nil {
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
			if b.c.editorHolds() {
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
		now = now.Add(editorHold + time.Millisecond)
		b.draw()
		if open := b.c.editor != nil; open == moves {
			t.Errorf("with a finger that moves %v the menu is open %v", moves, open)
		}
	}
}
