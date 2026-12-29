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
	Own    []uint8 // or red, green and blue of each, whatever the gradient
	// Painted is another number whenever Picture has painted, and Rows are those it
	// did last, from and to.
	Painted int
	Rows    [2]int

	pic    *image.RGBA
	colors [256][3]float32 // what is painted at each place
	fresh  [2]int          // the rows changed since the picture, from and to
}

// PaintingGray is the place of a point in no color.
const PaintingGray = 255

// Changed says that the rows from one to before another are not as they were.
func (p *Painting) Changed(from, to int) {
	if p.fresh[0] >= p.fresh[1] {
		p.fresh = [2]int{from, to}
	}
	p.fresh = [2]int{min(p.fresh[0], from), max(p.fresh[1], to)}
}

// Picture is p in g's colors. It is made anew when either has changed, over the
// last one with again set, where nobody is still reading that.
func (p *Painting) Picture(g Gradient, again bool) *image.RGBA {
	high := len(p.Places) / p.Wide
	var colors [256][3]float32
	for i := range PaintingGray {
		t := float32(i) / (PaintingGray - 1)
		colors[i] = g.ColorAt(t, t, t, [3]float32{}, [3]float32{1, 1, 1}, t)
		for k, c := range colors[i] {
			colors[i][k] = clamp01(c)
		}
	}
	colors[PaintingGray] = [3]float32{0.5, 0.5, 0.5}
	if p.pic == nil {
		p.pic = image.NewRGBA(image.Rect(0, 0, p.Wide, high))
		p.fresh = [2]int{0, high}
	}
	if colors != p.colors {
		p.colors, p.fresh = colors, [2]int{0, high}
	}
	if p.fresh[0] >= p.fresh[1] {
		return p.pic
	}
	if !again {
		p.pic = &image.RGBA{Pix: slices.Clone(p.pic.Pix), Stride: p.pic.Stride, Rect: p.pic.Rect}
	}
	p.Rows = p.fresh
	from, to := p.fresh[0]*p.Wide, p.fresh[1]*p.Wide
	p.fresh = [2]int{}
	p.Painted++
	var inks [256][3]uint32
	for i, c := range colors {
		inks[i] = [3]uint32{uint32(c[0] * 255), uint32(c[1] * 255), uint32(c[2] * 255)}
	}
	for i := from; i < to; i++ {
		c, lit := &inks[p.Places[i]], uint32(p.Lit[i])
		o := p.pic.Pix[4*i : 4*i+4 : 4*i+4]
		if p.Own != nil {
			o[0], o[1], o[2], o[3] = p.Own[3*i], p.Own[3*i+1], p.Own[3*i+2], 255
			continue
		}
		o[0], o[1], o[2], o[3] = uint8(c[0]*lit/255), uint8(c[1]*lit/255), uint8(c[2]*lit/255), 255 //nolint:gosec // 255 at the most
	}
	return p.pic
}
