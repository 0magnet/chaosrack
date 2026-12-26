package rasterview

import (
	"image"
	"slices"
)

// Painting is a picture in the palette's colors, for a Surface: it is colored by
// whichever gradient it is drawn with.
type Painting struct {
	Wide int
	// Places are where along the gradient each point is, from the top row down, or
	// PaintingGray for one in no color.
	Places []uint8
	Lit    []uint8 // how bright each is, 255 as the gradient has it
	// Change is another number whenever they have changed (Changed).
	Change int

	pic      *image.RGBA
	gradient Gradient
	fresh    [2]int // the rows changed since the picture, from and to
}

// PaintingGray is the place of a point in no color.
const PaintingGray = 255

// Changed says that the rows from one to before another are not as they were.
func (p *Painting) Changed(from, to int) {
	if p.fresh[0] >= p.fresh[1] {
		p.fresh = [2]int{from, to}
	}
	p.fresh = [2]int{min(p.fresh[0], from), max(p.fresh[1], to)}
	p.Change++
}

// Picture is p in g's colors. It is made anew when either has changed, over the
// last one with again set, where nobody is still reading that.
func (p *Painting) Picture(g Gradient, again bool) *image.RGBA {
	high := len(p.Places) / p.Wide
	switch {
	case p.pic == nil:
		p.pic = image.NewRGBA(image.Rect(0, 0, p.Wide, high))
		p.fresh = [2]int{0, high}
	case p.gradient != g:
		p.fresh = [2]int{0, high}
	}
	if p.fresh[0] >= p.fresh[1] {
		return p.pic
	}
	if !again {
		p.pic = &image.RGBA{Pix: slices.Clone(p.pic.Pix), Stride: p.pic.Stride, Rect: p.pic.Rect}
	}
	from, to := p.fresh[0]*p.Wide, p.fresh[1]*p.Wide
	p.gradient, p.fresh = g, [2]int{}
	var colors [256][3]uint32
	one := [3]float32{1, 1, 1}
	for i := range colors {
		t := float32(i) / (PaintingGray - 1)
		c := [3]float32{0.5, 0.5, 0.5}
		if i < PaintingGray {
			c = g.ColorAt(t, t, t, [3]float32{}, one, t)
		}
		for k := range c {
			colors[i][k] = uint32(clamp01(c[k]) * 255)
		}
	}
	for i := from; i < to; i++ {
		c, lit := &colors[p.Places[i]], uint32(p.Lit[i])
		o := p.pic.Pix[4*i : 4*i+4 : 4*i+4]
		o[0], o[1], o[2], o[3] = uint8(c[0]*lit/255), uint8(c[1]*lit/255), uint8(c[2]*lit/255), 255 //nolint:gosec // 255 at the most
	}
	return p.pic
}
