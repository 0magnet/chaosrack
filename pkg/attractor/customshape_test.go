package attractor

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/knottube"
	"github.com/0magnet/chaosrack/pkg/onesided"
)

// customOf is s in the editor.
func customOf(s ShapeEquation) *CustomSystem {
	c := NewCustomSystem()
	c.KindSet(CustomShape)
	c.ranges, c.paramVal = s.Ranges, map[string]*float32{}
	for i, l := range s.Lines {
		c.SetEquation(i, l)
	}
	for name, v := range s.Constants {
		c.paramVal[name] = &v
	}
	c.Compile()
	return c
}

// A map's equations as typed take a point where the map's own step does, with
// its constants on the knobs of the same names.
func TestMapEquationsAreTheMaps(t *testing.T) {
	for _, key := range dynamics.MapKeys() {
		if slices.Contains(modelsWithoutEquations, key) {
			continue
		}
		is, ok := builtinEquations[key]
		if !ok || is.kind(key) != CustomMap {
			t.Errorf("%s has no equations", key)
			continue
		}
		c := NewCustomSystem()
		c.KindSet(CustomMap)
		c.paramVal = map[string]*float32{}
		for _, k := range dynamics.Params(key) {
			name := equationNames(k.Label)[0]
			if v, ok := is.params[name]; !ok || v != k.Def {
				t.Errorf("%s: %s is %g in the equations and %g on its knob", key, name, v, k.Def)
			}
			c.paramVal[name] = k.Value
		}
		for i, eq := range is.eq {
			c.SetEquation(i, eq)
		}
		c.Compile()
		if c.Err() != "" {
			t.Errorf("%s: %s", key, c.Err())
			continue
		}
		typed, _ := dynamics.MapFor(dynamics.CustomKey)
		own, _ := dynamics.MapFor(key)
		p := own.IC
		for i := range 2000 {
			x, y, _ := own.Step(p[0], p[1], p[2])
			tx, ty, _ := typed.Step(p[0], p[1], p[2])
			if math.Abs(x-tx) > 1e-9*(1+math.Abs(x)) || math.Abs(y-ty) > 1e-9*(1+math.Abs(y)) {
				t.Errorf("%s: step %d from %v goes to %v, %v and as typed to %v, %v", key, i, p, x, y, tx, ty)
				break
			}
			p = [3]float64{x, y}
		}
	}
	dynamics.ClearCustomMap()
}

// farthest is how far apart typed and own are at most, over the shape.
func farthest(c *CustomSystem, own func(u, v float64) [3]float64) float64 {
	at, far := c.shapeAt(), 0.0
	u, v := shapeSpan(c.ranges.U), shapeSpan(c.ranges.V)
	for i := range 41 {
		for j := range 41 {
			su, sv := float64(i)/40, float64(j)/40
			p, q := at(u(su), v(sv)), own(su, sv)
			far = max(far, math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2]))
		}
	}
	return far
}

// Every built-in model with a formula has the points that its formula gives.
func TestShapeEquationsAreTheModels(t *testing.T) {
	const near = 1e-5 // the ranges are float32
	check := func(name string, s ShapeEquation, net bool, own func(u, v float64) [3]float64) {
		c := customOf(s)
		if c.Err() != "" {
			t.Errorf("%s: %s", name, c.Err())
			return
		}
		if c.shapeNet() != net {
			t.Errorf("%s: a surface %v, want %v", name, c.shapeNet(), net)
		}
		if far := farthest(c, own); far > near {
			t.Errorf("%s is %g off", name, far)
		}
	}
	for form, name := range onesided.FormNames {
		for _, k := range [][]float64{{float64(form), 0, 1, 1, 24}, {float64(form), 0, 3, 0.6, 24}, {float64(form), 0.4, 1, 1, 24}} {
			s, ok := shapeOneSided(k)
			if ok != (k[1] == 0 || form == onesided.Roman) {
				t.Errorf("%s at morph %g is a formula: %v", name, k[1], ok)
			}
			if of := oneSidedShape(k); ok {
				check(name, s, true, func(u, v float64) [3]float64 { return of.At(u*of.Part, v) })
			}
		}
	}
	for form, name := range knottube.FormNames {
		k := []float64{float64(form), 2, 5, 0.3, 0.12, 20}
		s, ok := shapeKnot(k)
		if !ok {
			t.Errorf("%s is no formula", name)
		}
		of := knotShape(k)
		check(name, s, false, func(u, _ float64) [3]float64 { return of.At(0, 2*math.Pi*u) })
	}
	if _, ok := shapeKnot([]float64{knottube.Torus, 2, 4, 0.3, 0, 20}); ok {
		t.Error("two loops are one curve")
	}
	torus, _ := shapeTorus([]float64{1.5, 0.5, 30, 30, 0, 3})
	check("torus", torus, true, func(u, v float64) [3]float64 {
		out := 1.5 + 0.5*math.Cos(2*math.Pi*v)
		return [3]float64{out * math.Cos(2*math.Pi*u), out * math.Sin(2*math.Pi*u), 0.5 * math.Sin(2*math.Pi*v)}
	})
	beam := NewLissajousBeam()
	liss, _ := shapeLissajous([]float64{3, 2, 5})
	check("lissajou", liss, false, func(u, _ float64) [3]float64 {
		beam.t = 2 * math.Pi * u
		x, y, z := beam.At(0, 1)
		return [3]float64{float64(x), float64(y), float64(z)}
	})
}

// A shape is a curve until v is in it, breaks where it is nowhere, and bad text
// is an error and draws nothing.
func TestShapeLines(t *testing.T) {
	c := customOf(ShapeEquation{Lines: [3]string{"cos(u)", "sin(u)", "a*u"}, Constants: map[string]float32{"a": 0.1}, Ranges: shapeRangeDefault()})
	if l := c.ShapeLines(false); len(l.Indices) != 2*shapeCurveSteps || len(c.ShapeKnobsNow()) != 2 {
		t.Errorf("a curve of %d pieces with %d knobs", len(l.Indices)/2, len(c.ShapeKnobsNow()))
	}
	c.SetEquation(2, "a*v")
	c.Compile()
	net := c.ShapeLines(false)
	if want := 2 * 2 * 25 * shapeNetSteps; len(net.Indices) != want || len(c.ShapeKnobsNow()) != len(ShapeKnobs) {
		t.Errorf("a net of %d pieces with %d knobs, want %d", len(net.Indices)/2, len(c.ShapeKnobsNow()), want/2)
	}
	c.ranges.Lines = 1e9
	if l := c.ShapeLines(false); len(l.Vertices)/3 > 65536 {
		t.Errorf("%d points", len(l.Vertices)/3)
	}
	c.ranges.Lines = 24
	key := c.ShapeKey()
	c.SetParam("a", 0.2)
	if c.ShapeKey() == key {
		t.Error("a constant changes nothing")
	}

	c.SetEquation(2, "sqrt(cos(u))")
	c.Compile()
	l := c.ShapeLines(false)
	if n := len(l.Vertices) / 3; n < shapeCurveSteps/3 || n > shapeCurveSteps*2/3 || len(l.Indices)/2 != n-2 {
		t.Errorf("%d points and %d pieces of a curve in two parts", len(l.Vertices)/3, len(l.Indices)/2)
	}
	c.SetEquation(2, "tan(u)")
	c.Compile()
	if reach := ShapeReach(c.ShapeLines(false)); reach < 5 || reach > 40 {
		t.Errorf("a line with poles is fitted to %g", reach)
	}
	for _, bad := range []string{"x + u", "cos(u", "u &"} {
		c.SetEquation(2, bad)
		c.Compile()
		if c.Err() == "" || len(c.ShapeLines(false).Vertices) > 0 {
			t.Errorf("%q is drawn, error %q", bad, c.Err())
		}
	}
}

// One flavor at a time, and u and v are constants in all but the shape.
func TestCustomKinds(t *testing.T) {
	c := NewCustomSystem()
	for i, eq := range []string{"u*x", "v*y", "0"} {
		c.SetEquation(i, eq)
	}
	for k := range CustomKindNames {
		c.KindSet(CustomKind(k))
		c.Compile()
		if c.Kind() != CustomKind(k) {
			t.Errorf("kind %d is %d", k, c.Kind())
		}
		if CustomKind(k) == CustomShape {
			if c.Err() == "" {
				t.Error("x is a variable of a shape")
			}
			continue
		}
		if _, ok := c.Param("u"); !ok || c.Err() != "" || c.Params()[0] != "u" {
			t.Errorf("kind %d: constants %v, error %q", k, c.Params(), c.Err())
		}
	}
	dynamics.ClearCustomMap()
	dynamics.Unregister4(dynamics.CustomKey)
}

// modelsWithoutEquations are the maps the editor cannot type: one goes by dice,
// and two are each a table of settings.
var modelsWithoutEquations = []string{dynamics.PointFractalKey, dynamics.SymmetricIconKey, dynamics.SymmetricQuiltKey}
