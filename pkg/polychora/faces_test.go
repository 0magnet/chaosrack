package polychora

import "testing"

// Every solid has as many faces as it is said to, each with its panes inside the
// solid's own reach.
func TestSkinHasEveryFace(t *testing.T) {
	for form := range NumForms {
		s := Skin(Shape{Form: form, View: 0.6})
		sides := sidesOf[form]
		if got, want := len(s.Vertices)/5/sides, solids[form].faces; got != want {
			t.Errorf("%s: %d faces, want %d", FormNames[form], got, want)
		}
		if got, want := len(s.Triangles), solids[form].faces*3*(sides-2); got != want {
			t.Errorf("%s: %d corners of triangles, want %d", FormNames[form], got, want)
		}
		for v := s.Vertices; len(v) > 0; v = v[5:] {
			if d := v[0]*v[0] + v[1]*v[1] + v[2]*v[2]; d > 1.0001 {
				t.Fatalf("%s: a pane reaches %g", FormNames[form], d)
			}
			if v[4] < 0 || v[4] > 1 || solids[form].faces <= panesMost && (v[3] < 0 || v[3] > 1) {
				t.Fatalf("%s: a pane is at %g, %g of the picture", FormNames[form], v[3], v[4])
			}
		}
	}
}
