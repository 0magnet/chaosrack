package rasterview

import (
	"image"
	"image/color"
)

// brush is a square one that draws over what is there. What it is on is written once it
// has gone on, without what it covers there: a step of a thick line leaves a thin edge.
type brush struct {
	dst        *image.RGBA
	wide       int
	left, top  int // where it stands
	color      color.RGBA
	touching   bool
	fromMiddle int
}

// brushOf is a brush wide pixels across, centered on where it is put.
func brushOf(dst *image.RGBA, wide int) brush {
	return brush{dst: dst, wide: wide, fromMiddle: (wide - 1) / 2}
}

// put has the brush draw at x, y in c.
func (b *brush) put(x, y int, c [3]float32) {
	left, top := x-b.fromMiddle, y-b.fromMiddle
	if b.touching && (left != b.left || top != b.top) {
		for row := b.top; row < b.top+b.wide; row++ {
			if row < top || row >= top+b.wide {
				b.fill(row, b.left, b.left+b.wide)
				continue
			}
			b.fill(row, b.left, min(b.left+b.wide, left))
			b.fill(row, max(b.left, left+b.wide), b.left+b.wide)
		}
	}
	b.left, b.top, b.touching = left, top, true
	b.color = color.RGBA{uint8(clamp01(c[0]) * 255), uint8(clamp01(c[1]) * 255), uint8(clamp01(c[2]) * 255), 255}
}

// lift writes what the brush is still on.
func (b *brush) lift() {
	for row := b.top; b.touching && row < b.top+b.wide; row++ {
		b.fill(row, b.left, b.left+b.wide)
	}
	b.touching = false
}

// fill has the pixels from to to of the row in the brush's color, those in the picture.
func (b *brush) fill(row, from, to int) {
	r := &b.dst.Rect
	from, to = max(from, r.Min.X), min(to, r.Max.X)
	if row < r.Min.Y || row >= r.Max.Y || from >= to {
		return
	}
	at := (row-r.Min.Y)*b.dst.Stride + (from-r.Min.X)*4
	pix := b.dst.Pix[at : at+(to-from)*4]
	for ; len(pix) >= 4; pix = pix[4:] {
		pix[0], pix[1], pix[2], pix[3] = b.color.R, b.color.G, b.color.B, b.color.A
	}
}
