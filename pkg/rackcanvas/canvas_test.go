package rackcanvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// canvasNew is a canvas on a rack of its own in the cell look, drawn once
// at 900 by 700.
func canvasNew(t *testing.T) *Canvas { return canvasLookNew(t, false) }

// canvasLookNew is canvasNew in the page look when page is set.
func canvasLookNew(t *testing.T, page bool) *Canvas {
	t.Helper()
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	surf, err := controlsurface.New(r)
	if err != nil {
		t.Fatal(err)
	}
	c := New(surf, false)
	c.pageLook = page
	if got := c.Draw(image.Pt(900, 700), 1); len(got) != 1 || got[0] != image.Rect(0, 0, 900, 700) {
		t.Fatalf("the first frame redrew %v, want the whole image", got)
	}
	return c
}

// dialInView is a dial cell in view showing a knob that turns, and where its
// knob is in the image.
func dialInView(t *testing.T, c *Canvas) (int, image.Point) {
	t.Helper()
	for ci, cell := range c.surf.Layout.Cells {
		if cell.Kind != controlsurface.CellDial {
			continue
		}
		i := c.surf.Shown(ci)
		if i < 0 {
			continue
		}
		ctl := &c.surf.Controls[i]
		if ctl.IsSwitch || ctl.IsText || ctl.IsSelect || ctl.Max <= ctl.Min {
			continue
		}
		r := c.toDevice(cell.Rect)
		at := image.Pt((r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()*3)/4)
		if r.In(c.content) && at.Y < c.content.Max.Y-40 {
			return i, at
		}
	}
	t.Fatal("no dial in view")
	return 0, image.Point{}
}

func area(rs []image.Rectangle) int {
	n := 0
	for _, r := range rs {
		n += r.Dx() * r.Dy()
	}
	return n
}

// A frame with nothing changed redraws nothing, and turning a knob redraws
// its cell and the status line, not the window.
func TestCanvasRedrawsWhatChanged(t *testing.T) {
	c := canvasNew(t)
	if got := c.Draw(image.Pt(900, 700), 1); len(got) != 0 {
		t.Fatalf("a still frame redrew %v", got)
	}
	i, at := dialInView(t, c)
	before := c.surf.Controls[i].Value
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y - 30), Action: glterm.Move})
	if c.surf.Controls[i].Value == before {
		t.Fatalf("dragging %s up left it at %s", c.surf.Controls[i].ID, before)
	}
	got := c.Draw(image.Pt(900, 700), 1)
	if len(got) == 0 || area(got) > 900*700/10 {
		t.Fatalf("a knob's turn redrew %v (%d pixels)", got, area(got))
	}
	for _, r := range got {
		if !r.In(c.Image.Rect) {
			t.Fatalf("redrew %v outside the image", r)
		}
	}
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y - 30), Button: glterm.ButtonLeft, Action: glterm.Release})

	// The wheel steps the control under it.
	turned := c.surf.Controls[i].Value
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.WheelDown, Action: glterm.Press})
	if c.surf.Controls[i].Value == turned {
		t.Fatalf("the wheel left %s at %s", c.surf.Controls[i].ID, turned)
	}
}

// A new size or zoom redraws the whole window; Q asks the rack to stop.
func TestCanvasViewAndKeys(t *testing.T) {
	c := canvasNew(t)
	if got := c.Draw(image.Pt(1000, 700), 1); len(got) != 1 || got[0] != c.Image.Rect {
		t.Fatalf("a resize redrew %v", got)
	}
	if c.Key(glterm.KeyEvent{Rune: '+'}) {
		t.Fatal("+ stopped the rack")
	}
	if got := c.Draw(image.Pt(1000, 700), 1); len(got) != 1 || got[0] != c.Image.Rect {
		t.Fatalf("a zoom redrew %v", got)
	}
	if c.zoomFit {
		t.Fatal("+ left the zoom following the window")
	}
	c.Key(glterm.KeyEvent{Rune: '0', Mods: glterm.Alt})
	c.Draw(image.Pt(1000, 700), 1)
	if w, _ := c.contentSize(); !c.zoomFit || w < 990 || w > 1000 {
		t.Fatalf("Alt+0 fits the rack %d pixels wide in a window of 1000", w)
	}
	if c.Key(glterm.KeyEvent{Rune: 'q'}) {
		t.Fatal("q, a note on the page, stopped the rack")
	}
	if !c.Key(glterm.KeyEvent{Rune: 'q', Mods: glterm.Alt}) {
		t.Fatal("Alt+Q did not stop the rack")
	}
	if c.Key(glterm.KeyEvent{Rune: 'q', Mods: glterm.Ctrl}) {
		t.Fatal("Ctrl+Q stopped the rack")
	}
}

// A picture stretched to twice its size keeps its corners and blends
// between them.
func TestAStretchedPictureBlends(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := range 2 {
		src.SetRGBA(0, y, color.RGBA{0, 0, 0, 255})
		src.SetRGBA(1, y, color.RGBA{200, 200, 200, 255})
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	scaleBilinear(dst, dst.Rect, src, dst.Rect)
	left, right, mid := dst.RGBAAt(0, 0).R, dst.RGBAAt(7, 1).R, dst.RGBAAt(4, 0).R
	if left > 5 || right < 195 || mid < 60 || mid > 160 {
		t.Fatalf("left %d, middle %d, right %d", left, mid, right)
	}
}

// Doubling a picture, a pixel over or not, blends as the general stretch
// does.
func TestADoubledPictureBlendsAsAnyStretch(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 13, 7))
	for i := range src.Pix {
		src.Pix[i] = uint8(i * 37 % 251) //nolint:gosec // a test pattern
	}
	for _, size := range []image.Point{{26, 14}, {27, 15}} {
		r := image.Rectangle{Max: size}
		double := image.NewRGBA(r)
		scaleBilinear(double, r, src, r)
		// The general stretch, over exactly twice, for the same pixels.
		general := image.NewRGBA(image.Rect(0, 0, 26, 14))
		bilinearAnySize(general, general.Rect, src, general.Rect)
		for y := range 14 {
			for x := range 26 {
				a, b := double.RGBAAt(x, y), general.RGBAAt(x, y)
				if d := int(a.R) - int(b.R); d < -1 || d > 1 || a.A != 255 {
					t.Fatalf("%v at %d,%d: %v, the general stretch %v", size, x, y, a, b)
				}
			}
		}
	}
}
