package attractor

import (
	"math"
	"testing"
)

// coupledAt is the pair run in with its knobs set as id, value pairs.
func coupledAt(set ...any) *CoupledPair {
	p := NewCoupledPair()
	for i := 0; i+1 < len(set); i += 2 {
		p.Set(set[i].(string), float32(set[i+1].(float64)))
	}
	p.Next(0)
	return p
}

// coupledGap is the mean distance between the two beams of fig at the same
// moment.
func coupledGap(fig Figure) float64 {
	n, sum := len(fig.Points)/2, 0.0
	for i := range n {
		a, b := fig.Points[i], fig.Points[n+i]
		sum += math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
	}
	return sum / float64(n)
}

// The two beams are two figures at COUPLE 0 and one past 1, and in the other
// view the line is a diagonal then.
func TestCoupledPairBecomesOneFigure(t *testing.T) {
	apart, together := coupledAt().FigureNext(0), coupledAt("coupled-couple", 1.8).FigureNext(0)
	if g := coupledGap(apart); g < 0.2 {
		t.Errorf("at COUPLE 0 the beams are only %.3f apart", g)
	}
	if g := coupledGap(together); g > 0.02 {
		t.Errorf("at COUPLE 1.8 the beams are %.3f apart", g)
	}
	off := func(set ...any) (most float64) {
		for _, p := range coupledAt(append(set, "coupled-view", 0.0)...).FigureNext(0).Points {
			most = max(most, math.Abs(p[0]-p[1]))
			if p[2] != 0 {
				t.Fatalf("x1 against x2 is off its plane: %v", p)
			}
		}
		return most
	}
	if o := off("coupled-couple", 1.8); o > 0.03 {
		t.Errorf("in step, x2 is up to %.3f off x1", o)
	}
	if o := off(); o < 0.5 {
		t.Errorf("apart, x2 is never more than %.3f off x1", o)
	}
}

// A link's knobs, which come a moment after the model, are what the pair is
// first seen at.
func TestCoupledPairOpensAtItsLink(t *testing.T) {
	p := coupledAt()
	p.Set("coupled-couple", 1.8)
	if g := coupledGap(p.FigureNext(0)); g > 0.02 {
		t.Errorf("a link at COUPLE 1.8 opens with the beams %.3f apart", g)
	}
	for range 10 {
		p.FigureNext(1.0 / 60)
	}
	p.Set("coupled-couple", 0)
	if g := coupledGap(p.FigureNext(1.0 / 60)); g > 0.02 {
		t.Errorf("COUPLE turned back to 0 throws the beams %.3f apart at once", g)
	}
}

// Model Out has one in each of its first two outputs. They are two sounds at
// COUPLE 0 and one past 1, nothing steps on the way, and they part again.
func TestCoupledVoicesMerge(t *testing.T) {
	const rate, size = 48000, 441
	steps := math.Pow(2, -24.0/12)
	var v CoupledVoice
	for _, k := range modelCoupledPair.Knobs {
		v.Set(k.ID, k.Def)
	}
	var last [2]float64
	jump := 0.0
	play := func(seconds float64) (loud, differ float64) {
		out := [3][]float32{make([]float32, size), make([]float32, size), make([]float32, size)}
		n := 0
		for range int(seconds * rate / size) {
			v.Render(&out, size, steps, 0.6, rate)
			for i := range size {
				a, b := float64(out[0][i]), float64(out[1][i])
				jump = max(jump, math.Abs(a-last[0]), math.Abs(b-last[1]))
				last = [2]float64{a, b}
				loud, differ, n = loud+a*a, differ+(a-b)*(a-b), n+1
				if d := float64(out[2][i]) - (a-b)/2; math.Abs(d) > 1e-6 {
					t.Fatalf("the third is not half the difference: off by %g", d)
				}
			}
		}
		return math.Sqrt(loud / float64(n)), math.Sqrt(differ / float64(n))
	}
	play(1)
	if loud, differ := play(2); loud < 0.05 || differ < loud/2 {
		t.Errorf("at COUPLE 0 the first is at %.3f and the two differ by %.3f", loud, differ)
	}
	v.Set("coupled-couple", 1.8)
	play(1)
	if loud, differ := play(1); loud < 0.05 || differ > loud/50 {
		t.Errorf("at COUPLE 1.8 the first is at %.3f and the two differ by %.3f", loud, differ)
	}
	v.Set("coupled-nudge", 1)
	if _, differ := play(0.02); differ < 0.005 {
		t.Errorf("a nudge moves them only %.4f apart", differ)
	}
	v.Set("coupled-couple", 0)
	play(2)
	if loud, differ := play(2); differ < loud/2 {
		t.Errorf("back at COUPLE 0 the first is at %.3f and the two differ by only %.3f", loud, differ)
	}
	if jump > 0.05 {
		t.Errorf("a sample is %.3f from the one before it", jump)
	}
}
