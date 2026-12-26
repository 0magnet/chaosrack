package soapfilm

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sheet"
)

func sub(a, b sheet.Point) sheet.Point { return sheet.Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func dot(a, b sheet.Point) float64     { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// each calls f for places over every piece of every film.
func each(f func(name string, p *piece, w complex128)) {
	for form := range films {
		for i := range films[form].pieces {
			p := &films[form].pieces[i]
			for _, u := range []float64{0.17, 0.38, 0.61, 0.83} {
				for _, v := range []float64{0.21, 0.42, 0.66, 0.79} {
					f(FormNames[form], p, p.place(u, v, 1))
				}
			}
		}
	}
}

// The derivatives' squares add up to nothing, which makes the surface minimal,
// and the metric is the same however far it is bent.
func TestTheFilmsAreMinimalAndDoNotStretch(t *testing.T) {
	const h = 1e-4
	each(func(name string, p *piece, w complex128) {
		a, b := p.at(w-h), p.at(w+h)
		var sum complex128
		size := 0.0
		for k := range a {
			d := (b[k] - a[k]) / (2 * h)
			sum += d * d
			size += real(d * cmplx.Conj(d))
		}
		if cmplx.Abs(sum) > 1e-4*size {
			t.Errorf("%s at %.2f: the squares add up to %.5f of %.3f", name, w, sum, size)
		}
		for _, bend := range []float64{0, 0.3, 0.7, 1} {
			phase := cmplx.Rect(1, -math.Pi/2*bend)
			at := func(d complex128) sheet.Point { return bent(p.hinged(w+d), phase) }
			across, up := sub(at(h), at(-h)), sub(at(1i*h), at(-1i*h))
			e, f, g := dot(across, across)/(4*h*h), dot(across, up)/(4*h*h), dot(up, up)/(4*h*h)
			if want := size / 2; math.Abs(e-want) > 1e-4*want || math.Abs(g-want) > 1e-4*want || math.Abs(f) > 1e-4*want {
				t.Errorf("%s at %.2f, bent %.1f: metric %.5f %.5f %.5f, want %.5f 0 %.5f", name, w, bend, e, f, g, want, want)
			}
			// The mean curvature is the part along the normal of the Laplacian.
			const step = 1e-3
			mid := at(0)
			var bow sheet.Point
			for _, d := range []complex128{step, -step, 1i * step, -1i * step} {
				for k, x := range sub(at(d), mid) {
					bow[k] += x / (step * step)
				}
			}
			if got := math.Sqrt(dot(bow, bow)) / want2(size); got > 1e-2 {
				t.Errorf("%s at %.2f, bent %.1f: mean curvature %.4f", name, w, bend, got)
			}
		}
	})
}

func want2(size float64) float64 { return math.Max(size/2, 1) }

// The known equations of the surfaces.
func TestTheFilmsAreTheOnesNamed(t *testing.T) {
	each(func(name string, p *piece, w complex128) {
		flat, turned := bent(p.hinged(w), 1), bent(p.hinged(w), -1i)
		x, y, z := flat[0], -flat[2], flat[1]
		bx, by, bz := turned[0], -turned[2], turned[1]
		var off float64
		switch name {
		case "catenoid":
			off = math.Hypot(x, y) - math.Cosh(z)
			if r := math.Hypot(bx, by); r > 1e-9 {
				off += math.Abs(bx*math.Cos(bz) + by*math.Sin(bz)) // straight out along each stair
			}
		case "scherk":
			off = math.Exp(z) - math.Cos(y)/math.Cos(x)
			off += math.Abs(math.Abs(math.Sin(bz)) - math.Abs(math.Sinh(bx)*math.Sinh(by)))
		default:
			return
		}
		if math.Abs(off) > 1e-6 {
			t.Errorf("%s at %.2f is %.6f off", name, w, off)
		}
	})
}

func TestTheFunctionsOfTheSquareLattice(t *testing.T) {
	if _, p := weierstrass(0.5); cmplx.Abs(p-complex(costaE1, 0)) > 1e-9 || math.Abs(costaE1-6.8751858) > 1e-6 {
		t.Errorf("℘(1/2) = %v and e1 = %v", p, costaE1)
	}
	if _, p := weierstrass(0.5 + 0.5i); cmplx.Abs(p) > 1e-9 {
		t.Errorf("℘((1+i)/2) = %v", p)
	}
}

// Unbent, the four quarters of Costa's surface join along every edge.
func TestCostaIsWhole(t *testing.T) {
	quarter := func(right, up int, u, v float64) sheet.Point {
		p := costaPiece(right, up)
		return bent(p.hinged(p.place(u, v, 1)), 1)
	}
	for _, s := range []float64{0.15, 0.4, 0.8} {
		for k := range 2 {
			for _, pair := range [][2]sheet.Point{
				{quarter(0, k, 1, s), quarter(1, k, 0, s)}, {quarter(1, k, 1, s), quarter(0, k, 0, s)},
				{quarter(k, 0, s, 1), quarter(k, 1, s, 0)}, {quarter(k, 1, s, 1), quarter(k, 0, s, 0)},
			} {
				if d := sub(pair[0], pair[1]); math.Sqrt(dot(d, d)) > 1e-6 {
					t.Errorf("the edges are %.6f apart at %.2f", math.Sqrt(dot(d, d)), s)
				}
			}
		}
	}
}

func TestTheFilmsAreDrawn(t *testing.T) {
	for form, name := range FormNames {
		for _, bend := range []float64{0, 0.5, 1} {
			l := Draw(Shape{Form: form, Bend: bend, Size: 1, Lines: 24})
			far := 0.0
			for v := l.Vertices; len(v) >= 3; v = v[3:] {
				p := sheet.Point{float64(v[0]), float64(v[1]), float64(v[2])}
				far = math.Max(far, math.Sqrt(dot(p, p)))
			}
			t.Logf("%s bent %.1f: %d lines, reach %.2f", name, bend, len(l.Indices)/2, far)
			if !(far > 0.8 && far < 1.6) {
				t.Errorf("%s bent %.1f reaches %.2f", name, bend, far)
			}
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	for form, name := range FormNames {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				Draw(Shape{Form: form, Bend: 0.4, Size: 1, Lines: 24})
			}
		})
	}
}
