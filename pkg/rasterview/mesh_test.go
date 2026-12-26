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

func TestMeshTrianglesFarthestFirst(t *testing.T) {
	// The square at z -0.5 is behind the one at 0.5, so its two triangles
	// come first, and every point keeps its u and v.
	square := func(z float32) []float32 {
		return []float32{-1, -1, z, 0, 0, 1, -1, z, 1, 0, 1, 1, z, 1, 1, -1, 1, z, 0, 1}
	}
	verts := append(square(0.5), square(-0.5)...)
	idx := []uint16{0, 1, 2, 0, 2, 3, 4, 5, 6, 4, 6, 7}
	tris := View{}.MeshTriangles(verts, idx, 40, 40, 2)
	if len(tris) != 4*3*4 {
		t.Fatalf("%d floats", len(tris))
	}
	// The first triangle is points 4, 5 and 6: u, v of point 5 is 1, 0.
	if u, v := tris[4+2], tris[4+3]; u != 1 || v != 0 {
		t.Fatalf("second point's u, v %v, %v", u, v)
	}
	// The near square is drawn last, over the far one, at the same place.
	far, near := tris[:24], tris[24:]
	if far[0] != near[0] || far[1] != near[1] {
		t.Fatalf("far %v near %v", far[:2], near[:2])
	}
}

// Through a triangle the picture has nothing on, the ground is seen, and one of
// the same mesh farther off only with Holes.
func TestRenderMeshHoles(t *testing.T) {
	for _, holes := range []bool{false, true} {
		dst := image.NewRGBA(image.Rect(0, 0, 20, 20))
		for i := range dst.Pix {
			dst.Pix[i] = 255
		}
		pic := image.NewRGBA(image.Rect(0, 0, 2, 1)) // clear on the left, red on the right
		pic.SetRGBA(1, 0, color.RGBA{255, 0, 0, 255})
		verts := []float32{-1, -1, 0.5, 0, 0, 3, -1, 0.5, 0, 0, -1, 3, 0.5, 0, 0, -1, -1, -0.5, 1, 0, 3, -1, -0.5, 1, 0, -1, 3, -0.5, 1, 0}
		View{Scale: 1, Holes: holes}.RenderMesh(dst, verts, []uint16{0, 1, 2, 3, 4, 5}, pic, 2)
		want := color.RGBA{255, 255, 255, 255}
		if holes {
			want = color.RGBA{255, 0, 0, 255}
		}
		if got := dst.RGBAAt(10, 10); got != want {
			t.Errorf("with Holes %t it is %v, want %v", holes, got, want)
		}
	}
}
