package rasterview

import "image"

// Surface is triangles with a picture on them, as RenderMesh draws them.
type Surface struct {
	Verts []float32 // x, y, z, u, v each, v 0 the picture's bottom row
	Faces []uint16  // three a triangle
	// Pic is the picture. With none, the gradient makes it (GradientPicture):
	// u is a place along the gradient and v how lit it is there.
	Pic *image.RGBA
	// PicChange is another number whenever Pic has been painted again.
	PicChange int
}

// The size of a GradientPicture.
const (
	gradientPictureW = 256
	gradientPictureH = 64
)

// GradientPicture draws g in dst for a Surface with no picture of its own:
// g's colors across, and up from unlit to the light's own white. It returns
// dst, or a new picture where dst is not one.
func GradientPicture(g Gradient, dst *image.RGBA) *image.RGBA {
	if dst == nil || dst.Rect.Dx() != gradientPictureW || dst.Rect.Dy() != gradientPictureH {
		dst = image.NewRGBA(image.Rect(0, 0, gradientPictureW, gradientPictureH))
	}
	one := [3]float32{1, 1, 1}
	for x := range gradientPictureW {
		t := float32(x) / (gradientPictureW - 1)
		c := g.ColorAt(t, t, t, [3]float32{}, one, t)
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
