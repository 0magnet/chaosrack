package uitool

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
)

// What a picture of a model must be to be worth a place on the model pages, and
// what the portraits tool and the tests refuse: a black one, one with almost
// nothing in it, one whose figure is small in the frame or cut off by it.

// pictureLit is the level a pixel's brightest channel must pass to count as
// drawn. JPEG noise round a line is under it.
const pictureLit = 48

// litLevel is the brightest channel of a pixel of img.
func litLevel(img image.Image, x, y int) uint32 {
	switch m := img.(type) {
	case *image.RGBA:
		p := m.Pix[m.PixOffset(x, y):]
		return uint32(max(p[0], p[1], p[2]))
	case *image.YCbCr:
		c := m.YCbCrAt(x, y)
		r, g, b := color.YCbCrToRGB(c.Y, c.Cb, c.Cr)
		return uint32(max(r, g, b))
	}
	r, g, b, _ := img.At(x, y).RGBA()
	return max(r, g, b) >> 8
}

// litBox is the smallest rectangle holding everything drawn in img.
func litBox(img image.Image) image.Rectangle {
	b := img.Bounds()
	box := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if litLevel(img, x, y) > pictureLit {
				box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
				box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
			}
		}
	}
	if box.Min.X >= box.Max.X {
		return image.Rectangle{}
	}
	return box
}

// pictureStats is how much of a picture is drawn: the share of its pixels
// that are lit, the share of its longer side the figure spans, and the share
// of the pixels along its edges that are lit.
func pictureStats(img image.Image) (lit, span, edge float64) {
	b := img.Bounds()
	var n, e int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if litLevel(img, x, y) <= pictureLit {
				continue
			}
			n++
			if x == b.Min.X || y == b.Min.Y || x == b.Max.X-1 || y == b.Max.Y-1 {
				e++
			}
		}
	}
	box := litBox(img)
	return float64(n) / float64(b.Dx()*b.Dy()),
		math.Max(float64(box.Dx())/float64(b.Dx()), float64(box.Dy())/float64(b.Dy())),
		float64(e) / float64(2*(b.Dx()+b.Dy()))
}

// pictureFault is what is wrong with a still, nil when nothing is.
// fills says it shows a whole screen, which reaches the edges.
func pictureFault(img image.Image, fills bool) error {
	lit, span, edge := pictureStats(img)
	switch {
	case lit < 0.0005:
		return fmt.Errorf("black: %.3f%% of it is drawn", 100*lit)
	case lit < 0.008:
		return fmt.Errorf("almost empty: %.2f%% of it is drawn", 100*lit)
	case span < 0.7:
		return fmt.Errorf("small: the figure spans %.0f%% of the frame", 100*span)
	case edge > 0.01 && !fills:
		return fmt.Errorf("cut off: %.1f%% of its edge is drawn on", 100*edge)
	}
	return nil
}

// stillFileFault is what is wrong with the colors of the still name in path.
func stillFileFault(name, path string) error {
	img, err := pictureRead(path)
	if err != nil {
		return err
	}
	if err := stillColorFault(name, img); err != nil {
		return fmt.Errorf("the still %s is %w", name, err)
	}
	return nil
}

// framesMoving is the share of the lit pixels that change from frame to
// frame, averaged over the loop.
func framesMoving(frames []*image.RGBA) float64 {
	var sum float64
	for i := 1; i < len(frames); i++ {
		a, b := frames[i-1].Pix, frames[i].Pix
		var lit, changed int
		for k := 0; k+2 < len(a) && k+2 < len(b); k += 4 {
			p, q := max(a[k], a[k+1], a[k+2]), max(b[k], b[k+1], b[k+2])
			if p <= pictureLit && q <= pictureLit {
				continue
			}
			lit++
			if d := int(p) - int(q); d > 24 || d < -24 {
				changed++
			}
		}
		if lit > 0 {
			sum += float64(changed) / float64(lit)
		}
	}
	return sum / float64(max(len(frames)-1, 1))
}

// loopLit is the least of a loop's frame that is drawn, and loopFillLit that of
// one that fills in, which may begin with a thin line.
const loopLit, loopFillLit = 0.002, 0.0005

// loopFault is what is wrong with an animation: a frame that is black or a
// loop in which nothing moves. Every eighth frame is read as a still is, but
// for its span, since a figure may be small on its way, and against least for
// how much is drawn.
func loopFault(frames []*image.RGBA, least float64) error {
	if len(frames) < 2 {
		return fmt.Errorf("%d frames", len(frames))
	}
	for i := 0; i < len(frames); i += max(len(frames)/8, 1) {
		if lit, _, _ := pictureStats(frames[i]); lit < least {
			return fmt.Errorf("frame %d is almost empty: %.2f%% of it is drawn", i, 100*lit)
		}
	}
	if m := framesMoving(frames); m < 0.002 {
		return fmt.Errorf("its frames do not differ")
	}
	return nil
}

// pictureRead reads a JPEG.
func pictureRead(path string) (image.Image, error) {
	f, err := os.Open(path) //nolint:gosec // one of the repository's pictures
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // only read
	return jpeg.Decode(f)
}
