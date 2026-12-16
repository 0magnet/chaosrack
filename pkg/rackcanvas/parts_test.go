package rackcanvas

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// partMarked is the part whose item's mark is mark.
func partMarked(t *testing.T, c *Canvas, mark string) *part {
	t.Helper()
	for i := range c.parts {
		if it := c.surf.Picture.Items[c.parts[i].item]; it != nil && it.Mark == mark {
			return &c.parts[i]
		}
	}
	t.Fatalf("no part marked %q", mark)
	return nil
}

// scrollTo brings surface point y into view and draws, and gives the middle
// of part p in the image.
func scrollTo(c *Canvas, p *part) image.Point {
	if c.partsPage {
		c.offset[1] = p.box[1]*c.scale - 150
	} else {
		c.offset[1] = (p.box[1]+margin)*c.scale - 150
	}
	c.clampOffset()
	c.Draw(image.Pt(900, 700), 1)
	r := c.partRect(p)
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

func click(c *Canvas, at image.Point) {
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Release})
}

func fillOf(it *rackpic.Item) int {
	if it == nil || it.Fill == nil {
		return -1
	}
	return *it.Fill
}

// The panel's screens are parts in their modules; a new picture of one is
// drawn, and the same picture again is not.
func TestTheScreensAreDrawnWhenTheyChange(t *testing.T) {
	for _, page := range []bool{false, true} {
		t.Run(lookName(page), func(t *testing.T) { screensDrawnWhenTheyChange(t, page) })
	}
}

// lookName names a look for a subtest.
func lookName(page bool) string {
	if page {
		return "page"
	}
	return "cells"
}

func screensDrawnWhenTheyChange(t *testing.T, page bool) {
	c := canvasLookNew(t, page)
	var scope *part
	screens := 0
	for i := range c.parts {
		if c.parts[i].kind == partScreen {
			screens++
			it := c.surf.Picture.Items[c.parts[i].item]
			m := c.surf.Page.ModuleAt(it.X+it.W/2, it.Y+it.H/2)
			if m >= 0 && strings.HasPrefix(c.surf.Layout.Modules[m].Key, "scope") && scope == nil {
				scope = &c.parts[i]
			}
		}
	}
	if screens < 7 || scope == nil {
		t.Fatalf("%d screens, a scope's %v", screens, scope)
	}
	scrollTo(c, scope)
	var want *rackpic.CanvasWant
	for _, w := range c.ScreenWants() {
		if w.Index == scope.item {
			want = &w
		}
	}
	if want == nil {
		t.Fatal("the scope in view is not wanted")
	}
	m := &rackpic.Image{W: want.W, H: want.H, Px: make([]byte, 3*want.W*want.H)}
	for i := range m.Px {
		m.Px[i] = 200
	}
	c.ScreensTake(map[int]*rackpic.Image{scope.item: m})
	got := c.Draw(image.Pt(900, 700), 1)
	r := c.partRect(scope)
	if len(got) == 0 || !r.Intersect(c.content).In(got[0]) {
		t.Fatalf("a new picture of the scope redrew %v, the scope is at %v", got, r)
	}
	mid := c.Image.RGBAAt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
	if mid != (color.RGBA{200, 200, 200, 255}) {
		t.Errorf("the scope's middle is %v", mid)
	}
	c.ScreensTake(map[int]*rackpic.Image{scope.item: m})
	if got := c.Draw(image.Pt(900, 700), 1); len(got) != 0 {
		t.Errorf("the same picture again redrew %v", got)
	}
}

// A click on a Matrix pad lights it through the rack, and a key held by the
// pointer is lit until it is let go.
func TestThePadsAndKeysTakeTheHand(t *testing.T) {
	for _, page := range []bool{false, true} {
		t.Run(lookName(page), func(t *testing.T) { padsAndKeysTakeTheHand(t, page) })
	}
}

func padsAndKeysTakeTheHand(t *testing.T, page bool) {
	c := canvasLookNew(t, page)
	pad := partMarked(t, c, "pad 3 2")
	before := fillOf(c.surf.Picture.Items[pad.item])
	click(c, scrollTo(c, pad))
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	if after := fillOf(c.surf.Picture.Items[pad.item]); after == before {
		t.Errorf("a click on a pad left its face at %06x", after)
	}
	if got := c.Draw(image.Pt(900, 700), 1); len(got) == 0 {
		t.Error("the lit pad was not drawn")
	}

	key := partMarked(t, c, "key 60")
	at := scrollTo(c, key)
	unlit := fillOf(c.surf.Picture.Items[key.item])
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	time.Sleep(20 * time.Millisecond)
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	if lit := fillOf(c.surf.Picture.Items[key.item]); lit == unlit {
		t.Errorf("a held key's face stayed %06x", lit)
	}
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Release})
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := c.surf.Refresh(); err != nil {
			t.Fatal(err)
		}
		if fillOf(c.surf.Picture.Items[key.item]) == unlit {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("a key let go stayed lit")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// keysHeard is a KeyPlayer that plays every key and remembers them.
type keysHeard struct{ keys []string }

func (k *keysHeard) KeyPlay(key string, down bool) bool {
	if down {
		k.keys = append(k.keys, key)
	}
	return true
}

// The rack plays the computer keyboard as the page does, but not while a
// text control is typed into: its letters are the text.
func TestTheKeysPlayButNotIntoATextControl(t *testing.T) {
	c := canvasNew(t)
	heard := &keysHeard{}
	c.keyPlayer = heard
	c.Key(glterm.KeyEvent{Rune: 'z'})
	c.KeyRelease(glterm.KeyEvent{Rune: 'z'})
	if len(heard.keys) != 1 || heard.keys[0] != "z" {
		t.Fatalf("z played %v, want [z]", heard.keys)
	}
	sel, _ := c.surf.Index("bay-visual-0-sel-all")
	if err := c.surf.Set(sel, "custom"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	c.Draw(image.Pt(900, 700), 1)
	eq, _ := c.surf.Index("custom-eq-0")
	for ci := range c.surf.Layout.Cells {
		if c.surf.Shown(ci) == eq {
			cr := c.toDevice(c.surf.Layout.Cells[ci].Rect)
			click(c, image.Pt((cr.Min.X+cr.Max.X)/2, cr.Min.Y+int(30*c.scale)))
		}
	}
	if c.edit == nil {
		t.Fatal("a click on the equation opened no field")
	}
	for _, r := range "zxq" {
		c.Key(glterm.KeyEvent{Rune: r})
	}
	if len(heard.keys) != 1 {
		t.Errorf("typing into the equation played %v", heard.keys[1:])
	}
}

// A click on a text control opens a field over it; what is typed is set by
// Enter, and Escape leaves the text as it was.
func TestATextControlIsTypedInto(t *testing.T) {
	c := canvasNew(t)
	sel, _ := c.surf.Index("bay-visual-0-sel-all")
	if err := c.surf.Set(sel, "custom"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	c.Draw(image.Pt(900, 700), 1)
	eq, _ := c.surf.Index("custom-eq-0")
	cell := -1
	for ci := range c.surf.Layout.Cells {
		if c.surf.Shown(ci) == eq {
			cell = ci
		}
	}
	if cell < 0 {
		t.Fatal("the first equation has no cell")
	}
	cr := c.toDevice(c.surf.Layout.Cells[cell].Rect)
	at := image.Pt((cr.Min.X+cr.Max.X)/2, cr.Min.Y+int(30*c.scale))
	if !at.In(c.content) {
		t.Fatalf("the equation's cell %v is not in view", cr)
	}
	click(c, at)
	if c.edit == nil {
		t.Fatal("a click on the equation opened no field")
	}
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnd})
	for _, r := range " + z" {
		if c.Key(glterm.KeyEvent{Rune: r}) {
			t.Fatal("typing stopped the rack")
		}
	}
	if got := c.Draw(image.Pt(900, 700), 1); len(got) == 0 {
		t.Error("typing drew nothing")
	}
	was := c.surf.Controls[eq].Value
	c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
	if c.edit != nil || c.surf.Controls[eq].Value != was+" + z" {
		t.Fatalf("Enter set %q, was %q", c.surf.Controls[eq].Value, was)
	}
	click(c, at)
	c.Key(glterm.KeyEvent{Rune: 'q'})
	c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
	if c.edit != nil || c.surf.Controls[eq].Value != was+" + z" {
		t.Fatalf("Escape left %q", c.surf.Controls[eq].Value)
	}
}

// A display writes numbers in seven segments and words in letters.
func TestADisplaysSegments(t *testing.T) {
	for s, want := range map[string]bool{"-12.5": true, "00:01:02": true, "  --.-": true, "n/a": false, "lat": false} {
		if segmentsFit(s) != want {
			t.Errorf("segmentsFit(%q) = %v", s, !want)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	ink := color.RGBA{255, 59, 48, 255}
	segmentsDraw(img, image.Rect(2, 2, 38, 18), "8", ink, img.Rect)
	lit := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] == 255 && img.Pix[i+1] == 59 {
			lit++
		}
	}
	if lit < 20 {
		t.Errorf("an 8 lit %d pixels", lit)
	}
}

// Timing reads a second of frames by the page's rules: the rate from the
// mean interval, and a frame half again as long as the shortest late.
func TestTimingReadsASecondOfFrames(t *testing.T) {
	var m timingMeter
	t0 := time.Unix(100, 0)
	if _, ok := m.read(t0); ok {
		t.Fatal("a reading before a second was up")
	}
	at := t0
	for range 59 {
		at = at.Add(16 * time.Millisecond)
		m.frame(at)
	}
	at = at.Add(40 * time.Millisecond)
	m.frame(at)
	says, ok := m.read(t0.Add(time.Second))
	if !ok {
		t.Fatal("no reading after a second")
	}
	if says["min"] != "016.0" || says["max"] != "040.0" {
		t.Errorf("min %q max %q", says["min"], says["max"])
	}
	if says["late"] != "001.7" {
		t.Errorf("late %q, want one frame in 59", says["late"])
	}
}

// A key held down plays once: X11's auto-repeat presses it again with no
// release between, and those presses play nothing. Let go, it plays again.
func TestAHeldKeyPlaysOnce(t *testing.T) {
	c := canvasNew(t)
	heard := &keysHeard{}
	c.keyPlayer = heard
	for range 25 {
		c.Key(glterm.KeyEvent{Rune: 'z'})
	}
	if len(heard.keys) != 1 {
		t.Fatalf("a held z played %d times, want once", len(heard.keys))
	}
	c.Key(glterm.KeyEvent{Rune: 'x'})
	c.KeyRelease(glterm.KeyEvent{Rune: 'z'})
	c.Key(glterm.KeyEvent{Rune: 'z'})
	if got := strings.Join(heard.keys, ""); got != "zxz" {
		t.Fatalf("played %q, want zxz", got)
	}
}
