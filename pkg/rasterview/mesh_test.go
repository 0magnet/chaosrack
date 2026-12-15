package rasterview

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderMeshNearestTriangleWins(t *testing.T) {
	// Two squares facing the viewer, the red one in front: the front one
	// shows where both cover a pixel, whichever is drawn last.
	pic := func(c color.RGBA) *image.RGBA {
		m := image.NewRGBA(image.Rect(0, 0, 2, 2))
		for i := range 4 {
			m.SetRGBA(i%2, i/2, c)
		}
		return m
	}
	square := func(z float32) []float32 {
		return []float32{-1, -1, z, 0, 0, 1, -1, z, 1, 0, 1, 1, z, 1, 1, -1, 1, z, 0, 1}
	}
	idx := []uint16{0, 1, 2, 0, 2, 3}
	dst := image.NewRGBA(image.Rect(0, 0, 40, 40))
	v := View{}
	v.RenderMesh(dst, square(0.5), idx, pic(color.RGBA{255, 0, 0, 255}), 2)
	v.RenderMesh(dst, square(-0.5), idx, pic(color.RGBA{0, 0, 255, 255}), 2)
	if c := dst.RGBAAt(20, 20); c.B != 255 {
		// Each call has its own depth: the second draws over the first.
		t.Fatalf("middle %v", c)
	}
	dst = image.NewRGBA(image.Rect(0, 0, 40, 40))
	both := append(square(0.5), square(-0.5)...)
	v.RenderMesh(dst, both, []uint16{4, 5, 6, 4, 6, 7, 0, 1, 2, 0, 2, 3}, pic(color.RGBA{0, 255, 0, 255}), 2)
	if c := dst.RGBAAt(20, 20); c.G != 255 || dst.RGBAAt(1, 1).G != 0 {
		t.Fatalf("middle %v corner %v", c, dst.RGBAAt(1, 1))
	}
}

func TestCameraSourceColorsByScreenPlace(t *testing.T) {
	// A picture red on its left half and blue on its right: a line across
	// the frame is red at its left end and blue at its right.
	pic := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for x := range 4 {
		for y := range 2 {
			c := color.RGBA{255, 0, 0, 255}
			if x >= 2 {
				c = color.RGBA{0, 0, 255, 255}
			}
			pic.SetRGBA(x, y, c)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, 80, 40))
	g := DefaultGradient()
	g.Source, g.Camera = SourceCamera, pic
	View{}.Render(dst, []float32{-1, 0, 0, 1, 0, 0}, []uint16{0, 1}, g)
	if l, r := dst.RGBAAt(25, 20), dst.RGBAAt(55, 20); l.R < 200 || r.B < 200 {
		t.Fatalf("left %v right %v", l, r)
	}
}
