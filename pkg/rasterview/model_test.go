package rasterview

import (
	"image"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// A recorded Model, posed and projected by its own uniforms, puts every
// vertex where the CPU put the segment it was also recorded as.
func TestModelLandsOnItsSegments(t *testing.T) {
	verts := []float32{0.5, 0.2, -0.3, -0.4, 0.6, 0.1, 0.2, -0.5, 0.4, -0.1, -0.2, -0.6}
	idx := []uint16{0, 1, 1, 2, 2, 3}
	for _, v := range []View{
		{AngleX: 0.4, AngleY: -1.1, AngleZ: 2},
		{AngleX: -0.2, AngleY: 0.7, Dist: 5, PanX: 0.1, PanY: -0.2, PixelAspect: 0.8},
	} {
		var l Lines
		l.ModelsWanted = true
		v.Record = &l
		v.Render(image.NewRGBA(image.Rect(0, 0, 320, 200)), verts, idx, DefaultGradient())
		if len(l.Models) != 1 {
			t.Fatalf("%d models recorded", len(l.Models))
		}
		m := l.Models[0]
		if m.Segments != [2]int{0, len(l.Segments)} {
			t.Fatalf("model stands for segments %v of %d", m.Segments, len(l.Segments))
		}
		pm := linedraw.Mul(m.Uniforms.P, m.Uniforms.M)
		for k, i := range idx {
			x, y, _ := linedraw.Apply(pm, verts[3*i], verts[3*i+1], verts[3*i+2])
			px, py := (float64(x)+1)/2*320, (float64(y)+1)/2*200
			sx, sy := float64(l.Segments[k*LinesVertex]), float64(l.Segments[k*LinesVertex+1])
			if math.Abs(px-sx) > 0.01 || math.Abs(py-sy) > 0.01 {
				t.Fatalf("view %+v vertex %d: model at %.2f %.2f, segment at %.2f %.2f", v, i, px, py, sx, sy)
			}
		}
	}
}

// A draw colored per vertex, dimmed or haloed stays segments alone.
func TestModelOnlyWhereTheShaderColors(t *testing.T) {
	verts := []float32{0, 0, 0, 1, 1, 1}
	for name, v := range map[string]View{"dimmed": {BackDim: 0.5}, "wide": {LineWidth: 6}} {
		l := Lines{ModelsWanted: true}
		v.Record = &l
		v.Render(image.NewRGBA(image.Rect(0, 0, 10, 10)), verts, []uint16{0, 1}, DefaultGradient())
		if len(l.Models) != 0 {
			t.Errorf("%s: recorded a model", name)
		}
	}
	l := Lines{ModelsWanted: true}
	View{Record: &l}.RenderColors(image.NewRGBA(image.Rect(0, 0, 10, 10)), verts, []uint16{0, 1}, DefaultGradient(), nil, [][3]float32{{1, 0, 0}, {0, 1, 0}})
	if len(l.Models) != 0 {
		t.Error("own colors: recorded a model")
	}
}
