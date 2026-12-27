package rackcanvas

import (
	"bytes"
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// sheetBench is a sheet of the catalog's panel, at two pixels to one.
func sheetBench(t *testing.T) (*Sheet, *rackpic.Picture) {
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
