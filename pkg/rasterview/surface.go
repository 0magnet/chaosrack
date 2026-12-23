package rasterview

import (
	"image"
	"slices"
)

// Surface is triangles with a picture on them, as RenderMesh draws them.
type Surface struct {
	Verts []float32 // x, y, z, u, v each, v 0 the picture's bottom row
	Faces []uint16  // three a triangle
	// Pic is the picture. With none, the gradient makes it (GradientPicture):
	// u is a place along the gradient and v how lit it is there.
	Pic *image.RGBA
	// PicChange is another number whenever Pic has been painted again.
	PicChange int
	// Whitened has the gradient's picture keep its last WhiteShare for white,
	// lit by v, for a surface that is not all in the palette's colors.
	Whitened bool
	// Over is how many of Faces, the last ones, are drawn over the rest
	// however far back they lie, as names are.
	Over int
}

// Layers are s's faces and the ones drawn over them.
func (s *Surface) Layers() (faces, over []uint16) {
	n := len(s.Faces) - min(max(s.Over, 0), len(s.Faces))
	return s.Faces[:n], s.Faces[n:]
}

// The size of a GradientPicture.
const (
	gradientPictureW = 256
	gradientPictureH = 64
)

// WhiteShare is how much of a Whitened surface's picture is white.
const WhiteShare = 1.0 / 16

// GradientPicture draws g in dst for a Surface with no picture of its own:
// g's colors across, and up from unlit to the light's own white. It returns
// dst, or a new picture where dst is not one. whitened is the Surface's.
func GradientPicture(g Gradient, dst *image.RGBA, whitened bool) *image.RGBA {
	if dst == nil || dst.Rect.Dx() != gradientPictureW || dst.Rect.Dy() != gradientPictureH {
		dst = image.NewRGBA(image.Rect(0, 0, gradientPictureW, gradientPictureH))
	}
	one := [3]float32{1, 1, 1}
	for x := range gradientPictureW {
		t, colored := float32(x)/(gradientPictureW-1), true
		if whitened {
			t /= 1 - WhiteShare
			colored = t < 1
			t = min(t, 1)
		}
		c := g.ColorAt(t, t, t, [3]float32{}, one, t)
		if !colored {
			c = one
		}
		for y := range gradientPictureH {
			lit := 1 - float32(y)/(gradientPictureH-1)
			shine := max(lit-0.85, 0) / 0.15
			o := dst.PixOffset(x, y)
			for a := range 3 {
				v := clamp01(c[a]) * min(lit/0.85, 1)
				dst.Pix[o+a] = uint8((v + (1-v)*0.7*shine*shine) * 255)
			}
			dst.Pix[o+3] = 255
		}
	}
	return dst
}

// Copy is s with vertices, faces and a picture of its own, for one kept while
// its model goes on to the next.
func (s *Surface) Copy() *Surface {
	c := *s
	c.Verts, c.Faces = slices.Clone(s.Verts), slices.Clone(s.Faces)
	if s.Pic != nil {
		pic := *s.Pic
		pic.Pix = slices.Clone(pic.Pix)
		c.Pic = &pic
	}
	return &c
}
