package rackcanvas

import (
	"encoding/json"
	"image"
	"math"
	"reflect"
	"slices"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Sheet is the page's whole panel in the page look, painted a piece at a time
// for a front end that scrolls and has its own hands: the page's own, which
// keeps the pieces in canvases under its panel (attractor panelcanvas_js.go).
type Sheet struct{ canvas *Canvas }

// SheetHole is a screen of the panel, which the sheet leaves clear: the item
// of the picture it is, and its place.
type SheetHole struct {
	Item int
	Rect image.Rectangle
}

// SheetNew is a sheet of the panel in pic, which the sheet keeps, at a scale
// of 1.
func SheetNew(pic *rackpic.Picture) (*Sheet, error) {
	surf, err := controlsurface.New(sheetRack{pic})
	if err != nil {
		return nil, err
	}
	s := &Sheet{canvas: New(surf, false)}
	s.canvas.chrome = panelAlone{} // no outlines round what a hand is on
	s.canvas.sheet = true
	s.ScaleSet(1)
	return s, nil
}

// ScaleSet makes the sheet scale pixels to a pixel of the picture. All of it
// has to be painted again.
func (s *Sheet) ScaleSet(scale float64) {
	c := s.canvas
	c.baseScale, c.scale = scale, scale
	c.knobs, c.discs = nil, nil // drawn for the scale before
	s.placesSet()
}

func (s *Sheet) placesSet() {
	c := s.canvas
	c.rack = image.Rectangle{Max: s.Size()}
	c.content = c.rack
	c.pageIndexBuild()
}

// Size is the sheet's, in pixels.
func (s *Sheet) Size() image.Point {
	w, h := s.canvas.contentSize()
	return image.Pt(w, h)
}

// PatchTake brings the sheet up to patch, and answers where it is to be
// painted again: rectangles that do not overlap, or whole for all of it.
func (s *Sheet) PatchTake(patch *rackpic.Patch) (changed []image.Rectangle, whole bool) {
	c := s.canvas
	pic := c.surf.Picture
	if patch.Full != nil {
		pic.Apply(patch)
		c.page = pageIndex{}
		s.placesSet()
		return nil, true
	}
	var moved []int
	for i, now := range patch.Items {
		var was *rackpic.Item
		if i >= 0 && i < len(pic.Items) {
			was = pic.Items[i]
		}
		if reflect.DeepEqual(was, now) {
			continue
		}
		if was != nil {
			changed = append(changed, c.pageItemRect(was).Inset(-1))
		}
		moved = append(moved, i)
	}
	if !pic.Apply(patch) || len(moved) == 0 {
		return nil, false
	}
	c.pageIndexBuild()
	return rectsMerge(append(changed, c.pageChangedRects(moved)...), c.content), false
}

// SheetUnlike is an item that is not as the sheet paints it.
type SheetUnlike struct {
	Item int
	Says string
}

// Unlike is what of patch the sheet does not have. PatchTake would take it in,
// but a patch of the whole panel as it is now should hold nothing new.
func (s *Sheet) Unlike(patch *rackpic.Patch) []SheetUnlike {
	items := s.canvas.surf.Picture.Items
	var out []SheetUnlike
	for i, now := range patch.Items {
		var was *rackpic.Item
		if i >= 0 && i < len(items) {
			was = items[i]
		}
		if !itemsLike(was, now) {
			out = append(out, SheetUnlike{Item: i, Says: itemSays(was) + " is now " + itemSays(now)})
		}
	}
	slices.SortFunc(out, func(a, b SheetUnlike) int { return a.Item - b.Item })
	return out
}

// itemsLike is whether a and b look the same. Where a part is gets rounded to a
// tenth of a pixel, which goes either way as the panel scrolls.
func itemsLike(a, b *rackpic.Item) bool {
	if a == nil || b == nil {
		return a == b
	}
	moved := func(p, q float64) bool { return math.Abs(p-q) > 0.15 }
	if moved(a.X, b.X) || moved(a.Y, b.Y) || moved(a.W, b.W) || moved(a.H, b.H) {
		return false
	}
	at := *b
	at.X, at.Y, at.W, at.H = a.X, a.Y, a.W, a.H
	return reflect.DeepEqual(a, &at)
}

func itemSays(it *rackpic.Item) string {
	if it == nil {
		return "nothing"
	}
	says, err := json.Marshal(it)
	if err != nil {
		return err.Error()
	}
	return string(says)
}

// Paint is r of the sheet, whose pixels are the image's own bytes from its
// first to its last. A hole is transparent black.
func (s *Sheet) Paint(r image.Rectangle) *image.RGBA {
	c := s.canvas
	c.Image = image.NewRGBA(r.Intersect(c.content))
	c.pageRepaint(c.Image.Rect)
	return c.Image
}

// PaintBehind is what the panel has behind the screen hole: a screen that is
// clear in places shows it there, or its own ground.
func (s *Sheet) PaintBehind(hole SheetHole) *image.RGBA {
	s.canvas.behind = hole.Item
	defer func() { s.canvas.behind = 0 }()
	return s.Paint(hole.Rect)
}

// Holes are the panel's screens.
func (s *Sheet) Holes() []SheetHole {
	var out []SheetHole
	for i, it := range s.canvas.surf.Picture.Items {
		if it != nil && it.Canvas != 0 {
			out = append(out, SheetHole{Item: i, Rect: s.canvas.pageToDevice(it.X, it.Y, it.W, it.H)})
		}
	}
	return out
}

// holeCut clears a screen's place in the image, but for its rounded corners.
func holeCut(img *image.RGBA, r, clip image.Rectangle, radius float64) {
	box := r.Intersect(clip).Intersect(img.Rect)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		in := 0
		if edge := radius - min(float64(y-r.Min.Y), float64(r.Max.Y-1-y)) - 0.5; edge > 0 {
			in = int(math.Round(radius - math.Sqrt(max(0, radius*radius-edge*edge))))
		}
		x0, x1 := max(box.Min.X, r.Min.X+in), min(box.Max.X, r.Max.X-in)
		if x0 < x1 {
			clear(img.Pix[img.PixOffset(x0, y):img.PixOffset(x1, y)])
		}
	}
}

// sheetRack is a rack of nothing but a picture. The page has the controls.
type sheetRack struct{ pic *rackpic.Picture }

func (sheetRack) Modules() ([]racksurface.Item, int, error) { return nil, 1, nil }
func (sheetRack) Controls() ([]racktui.Control, error)      { return nil, nil }
func (sheetRack) Set(string, string) error                  { return nil }
func (r sheetRack) Picture() (*rackpic.Picture, error)      { return r.pic, nil }
func (r sheetRack) PictureChanges(gen int) (*rackpic.Patch, error) {
	return &rackpic.Patch{Gen: gen}, nil
}
