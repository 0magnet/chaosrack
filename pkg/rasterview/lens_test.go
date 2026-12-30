package rasterview

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// A quad turned away is the same picture drawn pixel by pixel and in triangles, and
// what is on it is where PointPlace has it.
func TestAQuadIsSeenInPerspective(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			pic.SetRGBA(x, y, color.RGBA{uint8(4 * x), uint8(4 * y), 90, 255})
		}
	}
	q := Quad{BL: [3]float64{-1, -1, 0}, BR: [3]float64{1, -1, 0}, TL: [3]float64{-1, 1, 0}, Pic: pic}
	v := View{AngleX: 0.3, AngleY: 0.9, AngleZ: 0.2, Scale: 0.6, Lens: 0.41421356}
	const w, h, reach = 300, 200, math.Sqrt2
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	v.RenderQuad(m, q, reach)
	at := func(s, up float64) color.RGBA {
		x, y, _ := v.PointPlace([3]float64{2*s - 1, 2*up - 1, 0}, w, h, reach)
		return m.RGBAAt(int(x), int(y))
	}
	for _, p := range [][2]float64{{0.1, 0.1}, {0.9, 0.1}, {0.1, 0.9}, {0.9, 0.9}, {0.5, 0.5}} {
		c := at(p[0], p[1])
		if math.Abs(float64(c.R)-256*p[0]) > 8 || math.Abs(float64(c.G)-256*(1-p[1])) > 8 {
			t.Errorf("at %v of the quad the picture is %v", p, c)
		}
	}
	tris := v.QuadTriangles(q, w, h, reach)
	if len(tris) == 0 {
		t.Fatal("no triangles for a quad turned away")
	}
	for i := 0; i < len(tris); i += 4 {
		x, y, _ := v.PointPlace([3]float64{2*float64(tris[i+2]) - 1, 2*float64(tris[i+3]) - 1, 0}, w, h, reach)
		if math.Hypot(x-float64(tris[i]), y-float64(tris[i+1])) > 0.01 {
			t.Fatalf("a corner at %v, %v of the quad is at %v, %v, want %v, %v", tris[i+2], tris[i+3], tris[i], tris[i+1], x, y)
		}
	}
	if (View{Scale: 0.6, Lens: 0.41421356}).QuadTriangles(q, w, h, reach) != nil {
		t.Error("a quad seen face-on is cut up")
	}
}

// What is behind the eye is not drawn, and a line that passes it ends there.
func TestNothingBehindTheEyeIsDrawn(t *testing.T) {
	v := View{Scale: 2, Lens: 0.41421356} // the eye is 1.2 from the middle
	white := Gradient{Colors: 1, Base: [3]float32{1, 1, 1}}
	lit := func(points []float32, indices []uint16) (n int) {
		m := image.NewRGBA(image.Rect(0, 0, 100, 100))
		if indices == nil {
			v.Points = [2]int{0, len(points) / 3}
		}
		v.Render(m, points, indices, white)
		for i := 0; i < len(m.Pix); i += 4 {
			if m.Pix[i] > 0 {
				n++
			}
		}
		return n
	}
	if n := lit([]float32{0, 0, 1.4, 0.01, 0, -1.4}, nil); n != 1 {
		t.Errorf("%d points drawn, want the one before the eye", n)
	}
	if n := lit([]float32{0.1, 0, -1, 0.1, 0, 1}, []uint16{0, 1}); n < 5 {
		t.Errorf("a line past the eye drew %d pixels", n)
	}
}

// A picture on two large triangles lands where the camera has it, on the diagonal
// between them and off it.
func TestAPictureOnTwoTrianglesIsInPerspective(t *testing.T) {
	const w, h = 200, 100
	verts := []float32{-1, -1, 0, 0, 0, 1, -1, 0, 1, 0, -1, 1, 0, 0, 1, 1, 1, 0, 1, 1}
	v := View{AngleX: 0.5, AngleY: 0.9, Scale: 0.6, Lens: 0.41421356}
	p := v.projector(w, h, math.Sqrt2)
	got := v.MeshTriangles(verts, []uint16{0, 1, 2, 1, 3, 2}, w, h, math.Sqrt2)
	if len(got) != 2*meshCuts*meshCuts*3*4 {
		t.Fatalf("%d floats", len(got))
	}
	for i := 0; i+3 < len(got); i += 4 {
		x, y, _ := p.at(2*float64(got[i+2])-1, 2*float64(got[i+3])-1, 0)
		if math.Abs(x-float64(got[i])) > 1e-3 || math.Abs(y-float64(got[i+1])) > 1e-3 {
			t.Fatalf("the picture's %v, %v is at %v, %v and not %v, %v", got[i+2], got[i+3], got[i], got[i+1], x, y)
		}
	}
}
