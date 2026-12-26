package knottube

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sheet"
)

// determinant is the knot's: how many ways its shadow can be colored, near
// enough, and the same however the string lies. It is taken from the crossings
// seen from a side with none of them on top of another (K. Reidemeister, Knot
// Theory, 1932).
func determinant(t *testing.T, s Shape) int {
	t.Helper()
	const n = 1200
	var at [n + 1]sheet.Point
	for i := range at {
		p := s.At(0, 2*math.Pi*float64(i%n)/n)
		at[i] = sheet.Point{p[0] + 0.13*p[2], p[1] - 0.08*p[2], p[2]}
	}
	type crossing struct{ over, under float64 }
	var met []crossing
	for i := range n {
		a, b := at[i], at[i+1]
		for j := range i {
			c, d := at[j], at[j+1]
			ux, uy, vx, vy := b[0]-a[0], b[1]-a[1], d[0]-c[0], d[1]-c[1]
			by := ux*vy - uy*vx
			p := ((c[0]-a[0])*vy - (c[1]-a[1])*vx) / by
			q := ((c[0]-a[0])*uy - (c[1]-a[1])*ux) / by
			if !(p >= 0 && p < 1 && q >= 0 && q < 1) {
				continue
			}
			x := crossing{float64(i) + p, float64(j) + q}
			if a[2]+p*(b[2]-a[2]) < c[2]+q*(d[2]-c[2]) {
				x.over, x.under = x.under, x.over
			}
			met = append(met, x)
		}
	}
	slices.SortFunc(met, func(a, b crossing) int {
		if a.under < b.under {
			return -1
		}
		return 1
	})
	arc := func(at float64) int {
		k, _ := slices.BinarySearchFunc(met, at, func(c crossing, at float64) int {
			if c.under < at {
				return -1
			}
			return 1
		})
		return k % len(met)
	}
	m := make([][]float64, len(met))
	for i, x := range met {
		m[i] = make([]float64, len(met))
		m[i][arc(x.over)] += 2
		m[i][i]--
		m[i][(i+1)%len(met)]--
	}
	det := 1.0
	for size := len(met) - 1; size > 0; size-- {
		most := 0
		for i := range size {
			if math.Abs(m[i][size-1]) > math.Abs(m[most][size-1]) {
				most = i
			}
		}
		m[most], m[size-1] = m[size-1], m[most]
		det *= m[size-1][size-1]
		if det == 0 {
			return 0
		}
		for i := range size - 1 {
			k := m[i][size-1] / m[size-1][size-1]
			for j := range size {
				m[i][j] -= k * m[size-1][j]
			}
		}
	}
	return int(math.Round(math.Abs(det)))
}

// The determinants are those of the Knot Atlas.
func TestTheyAreTheKnotsNamed(t *testing.T) {
	for _, k := range []struct {
		s    Shape
		want int
	}{
		{Shape{Form: Torus, Around: 1, Through: 4}, 1},
		{Shape{Form: Torus, Around: 2, Through: 3}, 3},
		{Shape{Form: Torus, Around: 3, Through: 2}, 3},
		{Shape{Form: Torus, Around: 2, Through: 5}, 5},
		{Shape{Form: Torus, Around: 3, Through: 4}, 3},
		{Shape{Form: Torus, Around: 3, Through: 5}, 1},
		{Shape{Form: FigureEight}, 5},
		{Shape{Form: ThreeTwist}, 7},
		{Shape{Form: Stevedore}, 9},
		{Shape{Form: Square}, 9},
	} {
		k.s.Depth = 0.4
		if got := determinant(t, k.s); got != k.want {
			t.Errorf("%s (%d, %d) has determinant %d, want %d", FormNames[k.s.Form], k.s.Around, k.s.Through, got, k.want)
		}
	}
}

func TestTheTubesAreDrawn(t *testing.T) {
	for form, name := range FormNames {
		s := Shape{Form: form, Around: 2, Through: 3, Depth: 0.4, Thick: 0.12, Lines: 20}
		l := Draw(s)
		far := 0.0
		for v := l.Vertices; len(v) >= 3; v = v[3:] {
			p := sheet.Point{float64(v[0]), float64(v[1]), float64(v[2])}
			far = math.Max(far, math.Sqrt(dot(p, p)))
		}
		// Every ring is as far from the curve as the tube is thick, and the
		// tube closes without a twist in its last step.
		const rings, sides = 160, 10
		points := s.tube(0, rings, sides)
		for i := range rings + 1 {
			mid := s.At(0, 2*math.Pi*float64(i%rings)/rings)
			for j := range sides + 1 {
				d := along(points[i*(sides+1)+j], -1, mid)
				if math.Abs(math.Sqrt(dot(d, d))-s.Thick) > 1e-9 {
					t.Fatalf("%s: ring %d is %.4f from the curve", name, i, math.Sqrt(dot(d, d)))
				}
			}
		}
		seam := along(points[0], -1, points[rings*(sides+1)])
		if math.Sqrt(dot(seam, seam)) > 1e-9 {
			t.Errorf("%s: the tube is %.4f open", name, math.Sqrt(dot(seam, seam)))
		}
		t.Logf("%s: %d lines, reach %.2f", name, len(l.Indices)/2, far)
		if !(far > 0.8 && far < 1.5) {
			t.Errorf("%s reaches %.2f", name, far)
		}
	}
	for _, s := range []Shape{
		{Around: 12, Through: 12, Depth: 0.4, Thick: 0.1, Lines: 60},
		{Around: 11, Through: 12, Depth: 0.4, Thick: 0.1, Lines: 60},
		{Around: 12, Through: 12, Depth: 0.4, Lines: 60},
	} {
		l := Draw(s)
		if n := len(l.Vertices) / 3; n > 1<<16 || n < 3000 {
			t.Errorf("%d vertices", n)
		}
		if want := gcd(s.Around, s.Through); s.Strands() != want {
			t.Errorf("%d strands, want %d", s.Strands(), want)
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	for b.Loop() {
		Draw(Shape{Around: 2, Through: 3, Depth: 0.4, Thick: 0.12, Lines: 20})
	}
}
