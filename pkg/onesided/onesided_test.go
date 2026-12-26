package onesided

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sheet"
)

func sub(a, b sheet.Point) sheet.Point { return sheet.Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

func long(a sheet.Point) float64 { return math.Sqrt(a[0]*a[0] + a[1]*a[1] + a[2]*a[2]) }

// normal is square to the surface at u and v, on the side its u and v put it.
func normal(s Shape, u, v float64) sheet.Point {
	const h = 1e-5
	a, b := sub(s.At(u+h, v), s.At(u-h, v)), sub(s.At(u, v+h), s.At(u, v-h))
	n := sheet.Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
	l := long(n)
	return sheet.Point{n[0] / l, n[1] / l, n[2] / l}
}

// Once along the surface, the walker is where it began, at v's place across it,
// and stands on the other side of a surface with one side.
func TestTheyHaveOneSide(t *testing.T) {
	for form, name := range FormNames {
		for _, twists := range []int{1, 2, 3} {
			s := Shape{Form: form, Twists: twists, Part: 1}
			for _, v := range []float64{0.13, 0.29, 0.41, 0.77} {
				back := v
				switch {
				case form < KleinBottle && twists%2 == 1, form == Roman, form == Boy:
					back = 1 - v
				case form == KleinBottle:
					back = 0.5 - v
				}
				if d := long(sub(s.At(1, back), s.At(0, v))); d > 1e-9 {
					t.Errorf("%s, %d half turns: %.4f apart at v = %.2f", name, twists, d, v)
					continue
				}
				a, b := normal(s, 0, v), normal(s, 1, back)
				facing := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
				if want := float64(2*Sides(form, twists) - 3); math.Abs(facing-want) > 1e-4 {
					t.Errorf("%s, %d half turns: the normals make %.3f at v = %.2f, want %.0f", name, twists, facing, v, want)
				}
			}
		}
	}
}

// The Roman surface has points where it pinches, and Boy's is smooth everywhere.
func TestBoysSurfaceHasNoPinch(t *testing.T) {
	least := map[int]float64{}
	for _, form := range []int{Roman, Boy} {
		s, small := Shape{Form: form}, math.Inf(1)
		const h = 1e-5
		for i := range 120 {
			for j := range 120 {
				u, v := float64(i)/120, float64(j)/120
				a, b := sub(s.At(u+h, v), s.At(u-h, v)), sub(s.At(u, v+h), s.At(u, v-h))
				n := sheet.Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
				// All of v = 1/2 is the middle of the disk.
				if math.Abs(v-0.5) > 0.03 {
					small = math.Min(small, long(n)/(4*h*h))
				}
			}
		}
		least[form] = small
	}
	t.Logf("least area: Roman %.4f, Boy %.4f", least[Roman], least[Boy])
	if least[Roman] > 0.05 || least[Boy] < 0.1 {
		t.Errorf("least area: Roman %.4f, Boy %.4f", least[Roman], least[Boy])
	}
}

func TestTheyAreDrawn(t *testing.T) {
	for form, name := range FormNames {
		for _, morph := range []float64{0, 0.5, 1} {
			l := Draw(Shape{Form: form, Morph: morph, Twists: 1, Part: 1, Lines: 20})
			far, lo, hi := 0.0, 9.0, -9.0
			for v := l.Vertices; len(v) >= 3; v = v[3:] {
				far = math.Max(far, long(sheet.Point{float64(v[0]), float64(v[1]), float64(v[2])}))
				lo, hi = math.Min(lo, float64(v[1])), math.Max(hi, float64(v[1]))
			}
			t.Logf("%s morph %.1f: %d lines, reach %.2f, y %.2f to %.2f", name, morph, len(l.Indices)/2, far, lo, hi)
			if !(far > 0.55 && far < 1.4) {
				t.Errorf("%s morphed %.1f reaches %.2f", name, morph, far)
			}
		}
	}
	if l := Draw(Shape{Part: 1, Lines: 60, Form: KleinBottle}); len(l.Vertices)/3 >= 1<<16 {
		t.Errorf("%d vertices", len(l.Vertices)/3)
	}
}

func BenchmarkDraw(b *testing.B) {
	for b.Loop() {
		Draw(Shape{Form: KleinBottle, Part: 1, Lines: 20})
	}
}
