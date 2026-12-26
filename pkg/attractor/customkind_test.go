package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

func turned(c *CustomSystem, k CustomKind) *CustomSystem {
	c.KindTurn(k)
	c.Compile()
	return c
}

func TestEachKindStartsWithAFigure(t *testing.T) {
	defer NewCustomSystem().Compile()
	for from := range customKinds {
		c := NewCustomSystem()
		turned(c, from)
		for k := range customKinds {
			turned(c, k)
			if c.Err() != "" || c.eq != customStart(k).lines {
				t.Fatalf("from %d, kind %d has %q: %s", from, k, c.eq, c.Err())
			}
		}
	}
	c := NewCustomSystem()
	turned(c, CustomSurface)
	_, pv := c.SurfaceKey()
	if lines := c.SurfaceLines(pv, 18, 56); len(lines) < 6000 {
		t.Errorf("the surface has %d numbers", len(lines))
	}
	turned(c, CustomShape)
	if !c.ShapeSkinned() {
		t.Error("the shape is no surface")
	}
	turned(c, CustomMap)
	m, ok := dynamics.MapFor(dynamics.CustomKey)
	if !ok {
		t.Fatal("the map does not run")
	}
	x, y, z := 0.1, 0.1, 0.0
	seen := map[[2]int]bool{}
	for range 20000 {
		x, y, z = m.Step(x, y, z)
		seen[[2]int{int(math.Floor(x * 20)), int(math.Floor(y * 20))}] = true
	}
	if !(math.Abs(x) < 3 && math.Abs(y) < 3) || len(seen) < 1000 {
		t.Errorf("the map is at %g, %g and has been to %d places", x, y, len(seen))
	}
}

func TestKindKeepsWhatIsTyped(t *testing.T) {
	defer NewCustomSystem().Compile()
	c := NewCustomSystem()
	c.Compile()
	c.SetParam("rho", 20)
	turned(turned(c, CustomShape), CustomFlow)
	if v, _ := c.Param("rho"); v != 20 {
		t.Errorf("a constant of the example goes back to %g", v)
	}
	const typed = "sigma*(y - x) + 1"
	c.SetEquation(0, typed)
	c.Compile()
	c.KindTurn(CustomSurface)
	if c.Equation(0) != typed {
		t.Errorf("what was typed is %q in a kind not used before", c.Equation(0))
	}
	turned(c, CustomFlow)
	if c.Equation(0) != typed {
		t.Errorf("turned back it is %q", c.Equation(0))
	}
	c.KindTurn(CustomSurface)
	const surface = "x^2 + y^2 - 1"
	c.SetEquation(0, surface)
	turned(turned(c, CustomFlow), CustomSurface)
	if c.Equation(0) != surface {
		t.Errorf("the surface typed is %q", c.Equation(0))
	}
	turned(c, CustomFlow)
	if c.Equation(0) != typed {
		t.Errorf("the flow typed is %q", c.Equation(0))
	}
	c.KindsForget()
	c.KindTurn(CustomSurface)
	if c.Equation(0) != typed {
		t.Errorf("after a link the surface is %q", c.Equation(0))
	}
}
