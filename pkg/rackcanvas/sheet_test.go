package rackcanvas

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// sheetBench is a sheet of the catalog's panel, at two pixels to one.
func sheetBench(t testing.TB) (*Sheet, *rackpic.Picture) {
	t.Helper()
	cat, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	pic := *cat.Picture
	pic.Items = append([]*rackpic.Item(nil), pic.Items...)
	s, err := SheetNew(&pic)
	if err != nil {
		t.Fatal(err)
	}
	s.ScaleSet(2)
	return s, &pic
}

// A place painted in pieces is the place painted at once.
func TestSheetPiecesMeet(t *testing.T) {
	s, _ := sheetBench(t)
	whole := s.Paint(image.Rect(300, 200, 700, 500))
	for _, r := range []image.Rectangle{image.Rect(300, 200, 511, 333), image.Rect(511, 200, 700, 333), image.Rect(300, 333, 700, 500)} {
		piece := s.Paint(r)
		if piece.Rect != r {
			t.Fatalf("asked for %v, painted %v", r, piece.Rect)
		}
		for y := r.Min.Y; y < r.Max.Y; y++ {
			a := piece.Pix[piece.PixOffset(r.Min.X, y):][:4*r.Dx()]
			b := whole.Pix[whole.PixOffset(r.Min.X, y):][:4*r.Dx()]
			if !bytes.Equal(a, b) {
				t.Fatalf("row %d of %v differs from the whole", y, r)
			}
		}
	}
}

// A screen is a hole in the sheet, and nothing else is.
func TestSheetLeavesItsScreensClear(t *testing.T) {
	s, _ := sheetBench(t)
	holes := s.Holes()
	if len(holes) == 0 {
		t.Fatal("the panel has no screens")
	}
	seen, open := 0, 0
	for _, h := range holes {
		if h.Rect.Dx() < 8 || h.Rect.Dy() < 8 {
			continue
		}
		img := s.Paint(h.Rect.Inset(-6))
		if _, _, _, a := img.At(h.Rect.Min.X-5, (h.Rect.Min.Y+h.Rect.Max.Y)/2).RGBA(); a == 0 {
			t.Errorf("beside the screen %v the sheet is clear", h.Rect)
		}
		seen++
		if _, _, _, a := img.At((h.Rect.Min.X+h.Rect.Max.X)/2, (h.Rect.Min.Y+h.Rect.Max.Y)/2).RGBA(); a == 0 {
			open++
		}
	}
	// A few have a mark in their middle, as a dimmed module has.
	if seen == 0 || open*4 < seen*3 {
		t.Errorf("%d of %d screens are clear", open, seen)
	}
}

// A patch asks for the places it changes, the ones left included, and for
// nothing when nothing looks another way.
func TestSheetPaintsWhatAPatchChanges(t *testing.T) {
	s, pic := sheetBench(t)
	at := -1
	for i, it := range pic.Items {
		if it != nil && it.Canvas == 0 && it.Text != "" && it.W > 10 && it.X > 100 {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatal("no text on the panel")
	}
	was := *pic.Items[at]
	same := was
	if rects, whole := s.PatchTake(&rackpic.Patch{Items: map[int]*rackpic.Item{at: &same}}); whole || len(rects) != 0 {
		t.Errorf("the same item again asked for %v", rects)
	}
	moved := was
	moved.X -= 60
	rects, whole := s.PatchTake(&rackpic.Patch{Items: map[int]*rackpic.Item{at: &moved}})
	if whole {
		t.Fatal("one item asked for the whole panel")
	}
	covered := func(x, y float64) bool {
		for _, r := range rects {
			if image.Pt(int(2*x), int(2*y)).In(r) {
				return true
			}
		}
		return false
	}
	for _, it := range []rackpic.Item{was, moved} {
		if !covered(it.X+it.W/2, it.Y+it.H/2) {
			t.Errorf("the item at %.0f,%.0f is not painted again by %v", it.X, it.Y, rects)
		}
	}
	if _, whole := s.PatchTake(&rackpic.Patch{Full: pic}); !whole {
		t.Error("a new picture does not ask for all of the panel")
	}
}

// Behind a screen is the panel up to it: no hole, and nothing drawn over it.
func TestSheetPaintsBehindAScreen(t *testing.T) {
	face, over := 0x102030, 0xffffff
	s, err := SheetNew(&rackpic.Picture{W: 100, H: 100, Items: []*rackpic.Item{
		{W: 100, H: 100, Fill: &face, Inlays: []float64{20, 20, 10, 10, 0, 0x405060}},
		{X: 10, Y: 10, W: 50, H: 50, Canvas: 1},
		{X: 40, Y: 40, W: 5, H: 5, Fill: &over},
	}})
	if err != nil {
		t.Fatal(err)
	}
	holes := s.Holes()
	if len(holes) != 1 {
		t.Fatalf("%d screens, want 1", len(holes))
	}
	img := s.PaintBehind(holes[0])
	for at, want := range map[image.Point]int{{X: 12, Y: 12}: face, {X: 42, Y: 42}: face, {X: 25, Y: 25}: 0x405060} {
		if got := img.RGBAAt(at.X, at.Y); got != rackpic.RGB(want) {
			t.Errorf("behind the screen at %v is %v, want %06x", at, got, want)
		}
	}
	if got := s.Paint(holes[0].Rect).RGBAAt(12, 12); got.A != 0 {
		t.Error("the sheet itself lost its hole")
	}
}

// A letter a typeface lacks is drawn from the Go font, as a browser falls back.
func TestTextFaceFallsBack(t *testing.T) {
	faces := textFaces{}
	f := faces.faceOf("chakra", 16, false)
	if f.glyph('ω').mask == nil || f.glyph('ω').mask != faces.faceAt(16, false).glyph('ω').mask {
		t.Error("a Greek letter is not the Go font's")
	}
	if f.glyph('A').mask == faces.faceAt(16, false).glyph('A').mask {
		t.Error("a Latin letter is not the typeface's own")
	}
}

// A view of the page's panel in tiles, at a tablet's scale and pinched to four
// times that.
func BenchmarkSheetView(b *testing.B) {
	for _, scale := range []float64{2, 8} {
		b.Run(fmt.Sprint(scale), func(b *testing.B) {
			s, _ := sheetBench(b)
			for b.Loop() {
				s.ScaleSet(scale)
				for y := range 4 {
					for x := range 4 {
						s.Paint(image.Rect(x*512, y*256, (x+1)*512, (y+1)*256))
					}
				}
			}
		})
	}
}

// A reading that changed, as many do each second.
func BenchmarkSheetReading(b *testing.B) {
	s, _ := sheetBench(b)
	for b.Loop() {
		s.Paint(image.Rect(1500, 700, 1560, 720))
	}
}

// A part put in later is painted where the page has it, not over all the rest.
func TestSheetPaintsALaterPartInItsPlace(t *testing.T) {
	red, green, blue := 0xff0000, 0x00ff00, 0x0000ff
	box := func(ink *int) *rackpic.Item { return &rackpic.Item{X: 10, Y: 10, W: 20, H: 20, Fill: ink} }
	s, err := SheetNew(&rackpic.Picture{W: 60, H: 60, Items: []*rackpic.Item{box(&red), box(&green)}})
	if err != nil {
		t.Fatal(err)
	}
	between := box(&blue)
	between.Place = 0.5
	s.PatchTake(&rackpic.Patch{Items: map[int]*rackpic.Item{2: between}})
	if got := s.Paint(image.Rect(0, 0, 60, 60)).RGBAAt(20, 20); got.G < 200 || got.B > 50 {
		t.Errorf("the part under another shows as %v", got)
	}
}

// What the sheet was not told of is named, and what it has is not.
func TestSheetUnlikeNamesWhatChanged(t *testing.T) {
	s, pic := sheetBench(t)
	patch := &rackpic.Patch{Items: map[int]*rackpic.Item{}}
	lit := -1
	for i, it := range pic.Items {
		if it == nil {
			continue
		}
		now := *it
		now.X += 0.1 // as the panel scrolls
		if lit < 0 && it.Fill != nil {
			lit = i
			ink := *it.Fill ^ 0xffffff
			now.Fill = &ink
		}
		patch.Items[i] = &now
	}
	if got := s.Unlike(patch); len(got) != 1 || got[0].Item != lit {
		t.Errorf("%d items named, want item %d alone: %v", len(got), lit, got)
	}
	patch.Items[lit] = nil
	if got := s.Unlike(patch); len(got) != 1 || !strings.HasSuffix(got[0].Says, "is now nothing") {
		t.Errorf("an item that went: %v", got)
	}
}
