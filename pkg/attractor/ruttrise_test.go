package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/soundraster"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// ruttKnobs are the Rutt-Etra's at its defaults with set over them.
func ruttKnobs(set map[string]float64) func(string) float64 {
	return func(id string) float64 {
		if v, ok := set[id]; ok {
			return v
		}
		for _, k := range modelRuttEtra.Knobs {
			if k.ID == id {
				return float64(k.Def)
			}
		}
		return 0
	}
}

// HEIGHT on color lifts a point by its color's place on the ramp, and on bright the
// scan is as it was.
func TestRuttEtraHeightIsTheColor(t *testing.T) {
	pic := videoin.TestPicture(0, 64, 48, nil)
	g := rasterview.DefaultGradient()
	g.Shift = 0.3
	if RuttColored(ruttKnobs(nil), 0) {
		t.Fatal("lifted by color with HEIGHT on bright")
	}
	knob := ruttKnobs(map[string]float64{RuttHeight: 1})
	for _, src := range []int{0, 1, 2, gradientSourceTrail, GradientSourceOff} {
		if !RuttColored(knob, src) {
			t.Fatalf("SRC %d is not lifted by color", src)
		}
		scan := RuttEtraOf(knob)
		scan.Rise, scan.Placed = RuttRise(knob, src, g, nil), true
		l := scan.Scan(pic, nil)
		f, box := RuttEtraFigure(l, float64(scan.Displace), src, false)
		if !f.Placed || len(f.Ages) != len(f.Points) || len(f.Points) == 0 {
			t.Fatalf("SRC %d: %d places for %d points", src, len(f.Ages), len(f.Points))
		}
		for i, p := range f.Points {
			want := (float64(g.Place(f.Ages[i])) - 0.5) * float64(scan.Displace)
			if src == GradientSourceOff {
				want = 0
			}
			if math.Abs(p[2]-want) > 1e-5 || p[2] < box[0][2]-1e-6 || p[2] > box[1][2]+1e-6 {
				t.Fatalf("SRC %d point %d stands at %g, its color at %g", src, i, p[2], want)
			}
		}
	}
	if RuttColored(knob, gradientSourceCamera) {
		t.Error("the picture's own colors have no ramp")
	}
	if !RuttColored(ruttKnobs(map[string]float64{RuttHeight: 1, RuttSource: 1}), gradientSourceCamera) {
		t.Error("a sound's lines have the gradient's colors with SRC on video")
	}
}

// Correlation, a line a moment: the lowest is now, and what was moves up a line each STEP.
func TestRuttEtraHeightRollsWithTheSound(t *testing.T) {
	knob := ruttKnobs(map[string]float64{RuttHeight: 1})
	const rate = 48000
	left, right := make([]float32, RuttPastWindow), make([]float32, RuttPastWindow)
	hear := func(p *RuttPast, sign float32) {
		for i := range left {
			left[i] = float32(math.Sin(2 * math.Pi * 440 * float64(i) / rate))
			right[i] = sign * left[i]
		}
		p.Hear(RuttMoment{Source: gradientSourceCorr, Left: left, Right: right, Rate: rate, Seconds: 1.0 / 60}, knob)
	}
	var p RuttPast
	hear(&p, 1)
	if got := p.at(30); got < 0.95 {
		t.Fatalf("alike left and right: %g", got)
	}
	for range 60 { // a second is 25 steps
		hear(&p, -1)
	}
	if now, was := p.at(0), p.at(40); now > 0.05 || was < 0.95 {
		t.Errorf("now %g, 40 steps ago %g", now, was)
	}
	for s := float32(0); s < 60; s += 0.25 {
		if d := p.at(s+0.25) - p.at(s); d < -0.01 || d > 0.3 {
			t.Fatalf("a jump of %g at %g steps", d, s)
		}
	}
	// The sound's own lines take it too, eased flat as their wave is.
	scan := RuttEtraOf(knob)
	scan.Rise, scan.Placed = RuttRise(knob, gradientSourceCorr, rasterview.DefaultGradient(), &p), true
	r := soundraster.New()
	l := r.Scan(scan, nil)
	if len(l.Places) != len(l.Vertices)/3 || len(l.Places) == 0 {
		t.Errorf("%d places for %d points", len(l.Places), len(l.Vertices)/3)
	}
}
