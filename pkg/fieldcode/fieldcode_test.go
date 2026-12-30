package fieldcode

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/equation"
)

// Every operation is what the equation itself says, and its derivative what the
// equation does a little farther on. A coordinate without one stays.
func TestCodeIsTheEquation(t *testing.T) {
	params := []string{"a", "b"}
	given := []float64{0.7, 2.6}
	for _, text := range []string{
		"a*(y - x)", "x*(b - z) - y", "x*y - a*z + 3", "x^2 - y^3/3", "x^-2", "y^a", "a^x", "y^x", "x^0", "-x^1.5",
		"sin(x)*cos(y)", "tan(x/2)", "asin(x/4)", "acos(x/4)", "atan(x*y)", "exp(-x)", "log(y)", "ln(x)*z", "sqrt(x + 1)", "abs(x - 1)", "abs(z)",
		"sinh(x)", "cosh(y)", "tanh(z*2)", "sign(z)*x", "floor(x*3)*y", "max(x, y, z)", "min(x, y, z)", "max(abs(x), a)", "x/(1 + y^2)", "w*x - w",
	} {
		code, err := Compile([4]string{text, "x"}, params, true)
		if err != nil {
			t.Fatal(err)
		}
		e, err := equation.ParseExpr(text)
		if err != nil {
			t.Fatal(err)
		}
		value := func(v [4]float64) float64 {
			var p []float64
			for _, name := range e.Params {
				p = append(p, given[placeOf(params, name)])
			}
			return e.Eval([5]float64{v[0], v[1], v[2], v[3]}, p, make([]float64, e.StackNeed()+2))
		}
		points := [][2][4]float64{{{0.3, 1.7, -1.2, 0.5}, {1, 0, 0, 0}}, {{1.3, 0.4, 0.9, -0.5}, {0.2, -0.7, 0.4, 0.3}}, {{2.1, 1.1, -0.3, 1}, {-0.6, 0.5, 0.1, 0.9}}}
		l := NewLanes(code, len(points))
		for k, p := range points {
			for i := range Dimensions {
				l.State[i][k], l.Apart[i][k] = p[0][i], p[1][i]
			}
			l.Params[0][k], l.Params[1][k] = given[0], given[1]
		}
		l.Map(1)
		for k, p := range points {
			const h = 1e-6
			before, after := p[0], p[0]
			for i := range Dimensions {
				before[i] -= h * p[1][i]
				after[i] += h * p[1][i]
			}
			want, part := value(p[0]), (value(after)-value(before))/(2*h)
			if got := l.State[0][k]; math.Abs(got-want) > 1e-12*(1+math.Abs(want)) {
				t.Errorf("%q at %v is %v, not %v", text, p[0], got, want)
			}
			if got := l.Apart[0][k]; math.Abs(got-part) > 1e-6*(1+math.Abs(part)) {
				t.Errorf("%q at %v along %v goes by %v, not %v", text, p[0], p[1], got, part)
			}
			if l.State[1][k] != p[0][0] || l.Apart[1][k] != p[1][0] || l.State[3][k] != p[0][3] {
				t.Errorf("%q: x is %v and by %v", text, l.State[1][k], l.Apart[1][k])
			}
		}
	}
	if _, err := Compile([4]string{"x + t"}, nil, true); err == nil {
		t.Error("an equation that names the time was taken")
	}
	if _, err := Compile([4]string{"x + c"}, params, true); err == nil {
		t.Error("an equation with a parameter that nobody has was taken")
	}
}

// One run alone goes exactly as one of many.
func TestSingleIsALane(t *testing.T) {
	code, err := Compile([4]string{"a*(y - x) + sin(z)", "x*(b - z) - y", "x*y - max(z, a)/3"}, []string{"a", "b"}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, flow := range []bool{true, false} {
		l, s := NewLanes(code, 1), NewSingle(code)
		s.Params[0], s.Params[1], s.State = 0.8, 1.1, [4]float64{0.1, 0.2, 0.3, 0.4}
		l.Params[0][0], l.Params[1][0] = 0.8, 1.1
		for i, v := range s.State {
			l.State[i][0] = v
		}
		for step := range 8 {
			if flow {
				l.Flow(1, 0.01)
				s.Flow(0.01)
			} else {
				l.Map(1)
				s.Map()
			}
			for i, v := range s.State {
				if v != l.State[i][0] {
					t.Fatalf("flow %v, step %d: coordinate %d is %v, not %v", flow, step, i, v, l.State[i][0])
				}
			}
		}
	}
}

// A flow goes round as it should: a circle's difference neither grows nor shrinks.
func TestFlowOfACircle(t *testing.T) {
	code, err := Compile([4]string{"-y", "x"}, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLanes(code, 1)
	l.State[0][0], l.Apart[1][0] = 1, 1
	const steps = 1000
	l.Flow(steps, 2*math.Pi/steps)
	if math.Hypot(l.State[0][0]-1, l.State[1][0]) > 1e-9 || math.Hypot(l.Apart[0][0], l.Apart[1][0]-1) > 1e-9 {
		t.Errorf("after a turn at %v, %v, the difference %v, %v", l.State[0][0], l.State[1][0], l.Apart[0][0], l.Apart[1][0])
	}
}

func BenchmarkFlow(b *testing.B) {
	code, err := Compile([4]string{"a*(y - x)", "x*(r - z) - y", "x*y - b*z"}, []string{"a", "r", "b"}, true)
	if err != nil {
		b.Fatal(err)
	}
	l := NewLanes(code, Wide)
	for k := range Wide {
		l.Params[0][k], l.Params[1][k], l.Params[2][k], l.State[0][k], l.Apart[0][k] = 10, 28, 8.0/3, 1, 1
	}
	for b.Loop() {
		l.Flow(1, 0.005)
		l.Apart = [Dimensions]Lane{l.Apart[0], l.Apart[1], l.Apart[2]}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/Wide, "ns/run/step")
}
