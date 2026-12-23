package rasterview

import "testing"

// Two surfaces made one keep their own colors, to the end of each palette.
func TestSurfacesJoinedKeepTheirColors(t *testing.T) {
	flat := func() *Surface {
		return &Surface{Verts: []float32{0, 0, 0, 0, 0.8, 1, 0, 0, 1, 0.8, 0, 1, 0, 0.5, 0.8}, Faces: []uint16{0, 1, 2}}
	}
	red, blue := Gradient{Colors: 1, Base: [3]float32{1, 0, 0}}, Gradient{Colors: 1, Base: [3]float32{0, 0, 1}}
	s, ok := SurfacesJoined([]*Surface{flat(), flat()}, []Gradient{red, blue})
	if !ok || len(s.Verts) != 30 || len(s.Faces) != 6 || s.Faces[3] != 3 {
		t.Fatalf("%v, %d floats, faces %v", ok, len(s.Verts), s.Faces)
	}
	for i := range 6 {
		c := s.Pic.RGBAAt(int(s.Verts[5*i+3]*float32(s.Pic.Rect.Dx())), s.Pic.Rect.Dy()/4)
		if first := i < 3; first != (c.R > 100) || first == (c.B > 100) {
			t.Errorf("vertex %d is colored %v", i, c)
		}
	}
	if _, ok := SurfacesJoined([]*Surface{{Pic: s.Pic}}, []Gradient{red}); ok {
		t.Error("a surface with a picture of its own is joined")
	}
}
