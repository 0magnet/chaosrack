package rasterview

import (
	"slices"
	"testing"
)

// A part painted again is as the whole painted anew, and what was handed out
// before stays as it was.
func TestPaintingPaintsWhatChanged(t *testing.T) {
	const wide = 16
	p := &Painting{Wide: wide, Places: make([]uint8, wide*wide), Lit: make([]uint8, wide*wide)}
	for i := range p.Places {
		p.Places[i], p.Lit[i] = uint8(i), uint8(255-i)
	}
	g := Gradient{Colors: 2, Base: [3]float32{1, 0, 0}, Mid: [3]float32{0, 1, 0}, Top: [3]float32{0, 0, 1}}
	first := p.Picture(g, false)
	was := slices.Clone(first.Pix)
	for i := 5 * wide; i < 7*wide; i++ {
		p.Places[i], p.Lit[i] = PaintingGray, 100
	}
	p.Changed(5, 7)
	second := p.Picture(g, false)
	if !slices.Equal(first.Pix, was) {
		t.Error("a picture handed out was painted over")
	}
	whole := (&Painting{Wide: wide, Places: p.Places, Lit: p.Lit}).Picture(g, true)
	if !slices.Equal(second.Pix, whole.Pix) {
		t.Error("the changed rows are not as the whole painted anew")
	}
	if c := second.RGBAAt(3, 6); c.R != c.G || c.G != c.B || c.R == 0 {
		t.Errorf("gray is %v", c)
	}
	if p.Picture(g, true) != second {
		t.Error("nothing changed, and it is another picture")
	}
}
