package panelatlas

import (
	"math"
	"testing"
)

// The blur and the coverage as they are written down, against the quicker
// ones the sprites are made with.
func TestTheQuickerBlurIsTheBlur(t *testing.T) {
	const w, h = 31, 23
	m := make([]float64, w*h)
	for i := range m {
		if y := i / w; y > 4 {
			m[i] = math.Abs(math.Sin(float64(i * i)))
		}
	}
	for _, sigma := range []float64{0.04, 0.5, 1.7, 3} {
		got := gaussianBlur(append([]float64(nil), m...), w, h, sigma)
		radius := int(math.Ceil(3 * sigma))
		var sum float64
		weight := func(k int) float64 { return math.Exp(-float64(k*k) / (2 * sigma * sigma)) }
		for k := -radius; k <= radius; k++ {
			sum += weight(k)
		}
		for i := range got {
			want := 0.0
			for ky := -radius; ky <= radius; ky++ {
				for kx := -radius; kx <= radius; kx++ {
					x, y := max(0, min(w-1, i%w+kx)), max(0, min(h-1, i/w+ky))
					want += weight(kx) * weight(ky) * m[y*w+x]
				}
			}
			if want /= sum * sum; sigma < 0.05 {
				want = m[i]
			}
			if math.Abs(got[i]-want) > 1e-12 {
				t.Fatalf("sigma %v: %v at %d, want %v", sigma, got[i], i, want)
			}
		}
	}
}

func TestTheQuickerCoverageIsTheCoverage(t *testing.T) {
	g := roundGrid{side: 40, scale: 1.25, phaseX: 0.25, phaseY: 0.5}
	for _, r := range []float64{0, 0.3, 5, 11.7, 30} {
		got := g.discCoverage(r, 1.5, -0.4)
		cx, cy := g.center()
		for i := range got {
			d := math.Hypot(float64(i%g.side)+0.5-cx-1.5*g.scale, float64(i/g.side)+0.5-cy+0.4*g.scale)
			if want := max(0, min(1, r*g.scale-d+0.5)); math.Abs(got[i]-want) > 1e-12 {
				t.Fatalf("r %v: %v at %d, want %v", r, got[i], i, want)
			}
		}
	}
}

// A pixel the gradient crosses at one rate is given its middle's color. That
// is what averaging every sample gives, to one step of a color.
func TestTheGradientIsTheAverageOfItsSamples(t *testing.T) {
	for _, css := range []string{
		"radial-gradient(circle at 35% 30%, rgb(90, 90, 96), rgb(20, 20, 24) 70%, rgb(0, 0, 0))",
		"linear-gradient(135deg, rgb(255, 255, 255), rgb(40, 40, 40) 40%, rgb(200, 10, 10))",
		"radial-gradient(farthest-corner at 50% 20%, rgba(255, 255, 255, 0.9) 0px, rgba(0, 0, 0, 0) 9px)",
		"repeating-linear-gradient(45deg, rgb(23, 23, 23), rgb(23, 23, 23) 2px, rgb(35, 35, 35) 1px, rgb(35, 35, 35) 4px)",
	} {
		bg, err := gradientParse(css)
		if err != nil {
			t.Fatal(err)
		}
		const r = 17.0
		g := roundGridFor(2*r, 0, 1.25, 0.25, 0)
		box := bg.layout(2*r, 2*r)
		clip := g.discCoverage(r, 0, 0)
		got := make([]premul, len(clip))
		Round{}.paintImage(got, g, clip, box, r)
		cx, cy := g.center()
		for i := range got {
			var want premul
			for s := range spriteSamples * spriteSamples {
				p := box.colorAt((float64(i%g.side)+(float64(s%spriteSamples)+0.5)/spriteSamples-cx)/g.scale+r,
					(float64(i/g.side)+(float64(s/spriteSamples)+0.5)/spriteSamples-cy)/g.scale+r)
				k := clip[i] / (spriteSamples * spriteSamples)
				want = premul{want.r + p.r*k, want.g + p.g*k, want.b + p.b*k, want.a + p.a*k}
			}
			if d := max(math.Abs(got[i].r-want.r), math.Abs(got[i].g-want.g), math.Abs(got[i].b-want.b), math.Abs(got[i].a-want.a)); d > 1.0/255 {
				t.Fatalf("%s: off by %.2f of a color step at %d, %d", css, d*255, i%g.side, i/g.side)
			}
		}
	}
}
