package attractor

import (
	"math"
	"testing"
)

// Every model that SKIN paints has a surface at its knobs' ends, with every
// corner at a place and in the picture's height.
func TestSkinnedModelsHaveASurface(t *testing.T) {
	for key, m := range modelsByKey {
		if !m.Skin {
			continue
		}
		if m.SoundFigure != nil {
			f, ok := NewSoundFigure(key).(SkinnedFigure)
			if !ok || len(f.Skin().Triangles) == 0 {
				t.Errorf("%s: SKIN has no surface", key)
			}
			continue
		}
		knobs := map[string]float64{}
		check := func(what string) {
			v, idx, ok := SkinMesh(key, func(id string) float64 { return knobs[id] }, 0)
			if !ok || len(idx) == 0 && what != "knots-thick least" {
				t.Errorf("%s, %s: SKIN has no surface", key, what)
				return
			}
			for _, n := range idx {
				p := v[5*int(n) : 5*int(n)+5]
				for _, x := range p {
					if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
						t.Fatalf("%s, %s: a corner is nowhere", key, what)
					}
				}
				if p[4] < -0.001 || p[4] > 1.001 {
					t.Fatalf("%s, %s: a corner is %g up the picture", key, what, p[4])
				}
			}
		}
		for _, k := range m.Knobs {
			knobs[k.ID] = float64(k.Def)
		}
		check("as it opens")
		for _, k := range m.Knobs {
			knobs[k.ID] = float64(k.Min)
			check(k.ID + " least")
			knobs[k.ID] = float64(k.Max)
			check(k.ID + " most")
			knobs[k.ID] = float64(k.Def)
		}
	}
}

func TestCustomShapeSkin(t *testing.T) {
	c := NewCustomSystem()
	c.KindSet(CustomShape)
	set := func(x, y, z string) {
		for i, eq := range []string{x, y, z} {
			c.SetEquation(i, eq)
		}
		c.Compile()
	}
	set("cos(u)", "sin(u)", "u")
	if c.ShapeSkinned() || len(c.ShapeSkin().Triangles) != 0 {
		t.Error("a curve has a surface")
	}
	set("cos(u)*sin(v/2)", "cos(v/2)", "sin(u)*sin(v/2)")
	if !c.ShapeSkinned() || len(c.ShapeSkin().Triangles) < 3*shapeSkinSteps*shapeSkinSteps {
		t.Error("a sphere has no surface")
	}
	// A pole is cut as the lines are, and no corner is left nowhere.
	set("u", "tan(v)", "sqrt(u-1)")
	s := c.ShapeSkin()
	if len(s.Triangles) == 0 {
		t.Fatal("a shape with a pole has no surface")
	}
	for _, n := range s.Triangles {
		for _, x := range s.Vertices[5*int(n) : 5*int(n)+3] {
			if math.IsNaN(float64(x)) || math.Abs(float64(x)) > 1e4 {
				t.Fatalf("a corner is at %g", x)
			}
		}
	}
}
