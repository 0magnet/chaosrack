package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A figure is framed when it is new and when its constants have come to rest,
// and is otherwise left as it is.
func TestAGridPathIsFramedWhenItsKnobsRest(t *testing.T) {
	var r GridPathRest
	if changed, due := r.Due([]float32{1}); !changed || !due {
		t.Fatal("a new figure is not framed")
	}
	frames := func(n int, at func(i int) float32) (dues []int) {
		for i := range n {
			if _, due := r.Due([]float32{at(i)}); due {
				dues = append(dues, i)
			}
		}
		return dues
	}
	if d := frames(200, func(int) float32 { return 1 }); len(d) != 0 {
		t.Errorf("a figure at rest was framed again in frames %v", d)
	}
	if d := frames(200, func(i int) float32 { return float32(min(i, 5)) }); len(d) != 1 || d[0] < 5+gridPathRestFrames {
		t.Errorf("a turned knob framed it in frames %v, want once, after it rested", d)
	}
	if d := frames(200, func(i int) float32 { return float32(i) }); len(d) < 2 || len(d) > 4 {
		t.Errorf("a knob that never rests framed it in frames %v", d)
	}
}

// Fitted, the box a figure fills is the shared one's.
func TestAGridPathFitsTheSharedBox(t *testing.T) {
	own, shared := GridPathBox{Mid: [3]float64{1, 2, 3}, Size: 2}, GridPathBox{Mid: [3]float64{0, 0, 27}, Size: 10}
	f := GridPathFitted(own, shared)
	if got := f.Point([3]float64{3, 2, 3}); got != [3]float64{10, 0, 27} {
		t.Errorf("a point two out from the middle is drawn at %v, want ten out", got)
	}
	if f := GridPathFitted(GridPathBox{Size: 1e-9}, shared); f.Scale != gridPathScaleMost {
		t.Errorf("a point is blown up %v times", f.Scale)
	}
	at := GridPathFit{}.Toward(f)
	if at != f {
		t.Error("a new figure eases in")
	}
	want := GridPathFitted(own, GridPathBox{Size: 40})
	for range 60 {
		at = at.Toward(want)
	}
	if math.Abs(at.Scale-want.Scale) > 1e-3 {
		t.Errorf("it came to scale %v, want %v", at.Scale, want.Scale)
	}
}

// A flow and a map have a box, and a smaller rho a smaller one.
func TestAGridPathBoxFollowsTheConstants(t *testing.T) {
	was := dynamics.LorenzR
	defer func() { dynamics.LorenzR = was }()
	size := func(rho float32) float64 { dynamics.LorenzR = rho; return GridPathBoxOf("lorenz").Size }
	if a, b := size(28), size(60); !(a > 0) || !(b > a*1.2) {
		t.Errorf("Lorenz is %v large at rho 28 and %v at 60", a, b)
	}
	if b := GridPathBoxOf("clifford"); !(b.Size > 0.5) {
		t.Errorf("Clifford is %v large", b.Size)
	}
}

func TestAMapOnACycleIsFewPlaces(t *testing.T) {
	var places map[[3]float32]struct{}
	cycle := func(n int) func(int) ([3]float32, bool) {
		return func(k int) ([3]float32, bool) { return [3]float32{float32(k % n)}, k < 5000 }
	}
	if !GridCloudFew(&places, cycle(8)) {
		t.Error("a cycle of 8 is not seen")
	}
	if GridCloudFew(&places, cycle(3000)) {
		t.Error("3000 places are taken for a cycle")
	}
}

func TestAGridFitComesToRest(t *testing.T) {
	fit := GridPathFit{From: [3]float64{1, 2, 3}, Scale: 1}
	want := GridPathFit{From: [3]float64{2, 0, 9}, To: [3]float64{1, 1, 1}, Scale: 3}
	for range 40 {
		fit = fit.Toward(want)
	}
	if fit != want {
		t.Errorf("still at %v after 40 frames, want %v", fit, want)
	}
}

// A flow that settles on a point has the way there to show, and one that does
// not has none.
func TestASettledFlowShowsItsWay(t *testing.T) {
	was := dynamics.LorenzR
	defer func() { dynamics.LorenzR = was }()
	for rho, settles := range map[float32]bool{0.5: true, 1: true, 10: true, 20: true, 28: false, 160: false} {
		dynamics.LorenzR = rho
		b := GridPathBoxOf("lorenz")
		if settled := len(b.Way) > 1; settled != settles || b.Size < 0.1 {
			t.Errorf("Lorenz at rho %v: way of %d points in a box %v large, want settled %v", rho, len(b.Way), b.Size, settles)
		}
	}
}

// No flow is taken for one that settles where it opens.
func TestNoFlowSettlesWhereItOpens(t *testing.T) {
	for key := range modelsByKey {
		if GridPathed(key) && !dynamics.IsMap(key) {
			if b := GridPathBoxOf(key); len(b.Way) > 0 {
				t.Errorf("%s settles, after %d points", key, len(b.Way))
			}
		}
	}
}
