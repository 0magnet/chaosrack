package attractor

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/pisano/pkg/pisano"
)

func turtlePointsNear(a, b turtlePoint, by float64) bool {
	d := turtleSum(a, 1, b, -1)
	return math.Sqrt(d.dot(d)) < by
}

// At 90 degrees and steps of one the free turtle walks pisano's walks, in both
// dimensions, and comes to the same end.
func TestTurtleFreeIsPisanosAtNinety(t *testing.T) {
	for m := 2; m <= 60; m++ {
		p := pisano.Compute(pisano.Fibonacci(), m, 0)
		for _, dim := range []int{2, 3} {
			f := newTurtleFree(turtleKey{dim: dim, angle: 90}, turtleReadsParity, p.Terms, true)
			w2, w3 := pisano.NewWalker(p), pisano.NewWalker3(p)
			for range 5 * len(p.Terms) {
				got, moved := f.next()
				var want turtlePoint
				var same bool
				if dim == 2 {
					var s pisano.Step
					s, same = w2.Next()
					want = turtlePoint{X: float64(s.To.X), Y: float64(s.To.Y)}
				} else {
					var s pisano.Step3
					s, same = w3.Next()
					want = turtlePointOf(s.To)
				}
				if moved != same || moved && !turtlePointsNear(got.to, want, 1e-6) {
					t.Fatalf("mod %d in %d-D: %v %v, pisano %v %v", m, dim, moved, got.to, same, want)
				}
			}
			s := f.shapeOf()
			closed, passes := pisano.Classify(p.Terms).Closed, pisano.Classify(p.Terms).Periods
			if dim == 3 {
				closed, passes = pisano.Classify3(p.Terms).Closed, pisano.Classify3(p.Terms).Periods
			}
			if s.closed != closed || closed && s.passes != passes {
				t.Errorf("mod %d in %d-D: %v after %d, pisano %v after %d", m, dim, s.closed, s.passes, closed, passes)
			}
		}
	}
}

// What a walk is said to come to is what it does: a round carries the line it
// turns about along itself by the drift, and a closed one is back where it was.
func TestTurtleShapeIsWhatTheWalkDoes(t *testing.T) {
	for _, angle := range []int{0, 1, 36, 60, 72, 89, 90, 91, 108, 120, 144, 179, 180} {
		for _, m := range []int{2, 5, 7, 10, 11, 25, 30} {
			for _, dim := range []int{2, 3} {
				p := pisano.Compute(pisano.Fibonacci(), m, 0)
				f := newTurtleFree(turtleKey{dim: dim, angle: angle, stride: turtleStrideTerm}, turtleReadsParity, p.Terms, true)
				s := f.shapeOf()
				var ends []turtlePoint
				rounds := 3
				if s.closed {
					rounds = s.passes
				}
				for range rounds {
					for range p.Terms {
						f.next()
					}
					ends = append(ends, f.at)
				}
				last := ends[len(ends)-1]
				if s.closed {
					if !turtlePointsNear(last, turtlePoint{}, 1e-5) {
						t.Errorf("%d degrees, mod %d, %d-D: %v, and is at %v", angle, m, dim, s, last)
					}
					for _, e := range ends[:len(ends)-1] {
						if turtlePointsNear(e, turtlePoint{}, 1e-6) && !turtlePointsNear(ends[0], turtlePoint{}, 1e-6) && !s.turns {
							t.Errorf("%d degrees, mod %d, %d-D: closed before %d", angle, m, dim, s.passes)
						}
					}
				}
				if s.turns { // as far from the line each round
					var far []float64
					for i, e := range append([]turtlePoint{{}}, ends...) {
						d := turtleSum(turtleSum(e, 1, s.mid, -1), 1, s.drift, -float64(i))
						far = append(far, math.Sqrt(d.dot(d)))
					}
					for _, d := range far {
						if math.Abs(d-far[0]) > 1e-5*(1+far[0]) {
							t.Errorf("%d degrees, mod %d, %d-D: %v from the line it turns about", angle, m, dim, far)
							break
						}
					}
				}
			}
		}
	}
}

// Paper folding: the terms are the creases of a strip folded in half over and
// over, and at 90 degrees the strip never crosses or retraces itself.
func TestTurtleFoldIsTheDragon(t *testing.T) {
	var creases []int
	for range 12 { // a new crease in the middle, and the first half back to front
		n := len(creases)
		creases = append(creases, 1)
		for i := n - 1; i >= 0; i-- {
			creases = append(creases, 3-creases[i])
		}
	}
	for i, c := range creases {
		if foldTerm(i) != c {
			t.Fatalf("crease %d is %d, folded it is %d", i, foldTerm(i), c)
		}
	}
	f := newTurtleFree(turtleKey{dim: 2, angle: 90}, turtleReadsParity, creases, false)
	seen := map[turtlePiece]bool{}
	for _, m := range f.there {
		piece, _ := turtlePieceOf(m)
		if seen[piece] {
			t.Fatalf("step %d has been walked before", m.index)
		}
		seen[piece] = true
	}
	if len(f.there) != 4095 {
		t.Fatalf("%d steps, want 4095", len(f.there))
	}
	// Corners may touch and never cross: at a point walked through twice, each
	// time by a square turn, the two turns are on opposite sides.
	at := map[turtlePoint][]turtlePoint{}
	for i := 1; i < len(f.there); i++ {
		in, out := f.there[i-1], f.there[i]
		side := turtleSum(turtleSum(out.to, 1, out.from, -1), 1, turtleSum(in.to, 1, in.from, -1), -1)
		at[out.from] = append(at[out.from], side)
	}
	for p, sides := range at {
		if len(sides) > 2 || len(sides) == 2 && !turtlePointsNear(sides[0], turtleSum(sides[1], -1, sides[1], 0), 1e-9) {
			t.Fatalf("at %v the strip crosses itself: %v", p, sides)
		}
	}
}

// turtleKoch are the corners of the Koch curve of the given order from the
// origin to 1 on the x axis.
func turtleKoch(order int) []turtlePoint {
	pts := []turtlePoint{{}, {X: 1}}
	for range order {
		next := pts[:1:1]
		for i := 1; i < len(pts); i++ {
			a, d := pts[i-1], turtleSum(pts[i], 1.0/3, pts[i-1], -1.0/3)
			sin, cos := turtleDegrees(60)
			top := turtlePoint{X: d.X*cos - d.Y*sin, Y: d.X*sin + d.Y*cos}
			b := turtleSum(a, 1, d, 1)
			next = append(next, b, turtleSum(b, 1, top, 1), turtleSum(a, 1, d, 2), pts[i])
		}
		pts = next
	}
	return pts
}

// Thue-Morse at 60 degrees comes to the Koch curve: the walks of 4^n terms,
// laid on it end to end, are ever nearer.
func TestTurtleThueMorseIsKochs(t *testing.T) {
	koch := turtleKoch(7)
	last := 1.0
	for n := 3; n <= 6; n++ {
		terms := make([]int, 1<<(2*n))
		for i := range terms {
			terms[i] = thueTerm(i)
		}
		f := newTurtleFree(turtleKey{dim: 2, angle: 60}, turtleReadsApart, terms, false)
		pts := []turtlePoint{{}}
		for _, m := range f.there {
			pts = append(pts, m.to)
		}
		end := pts[len(pts)-1]
		size := end.dot(end)
		worst := [2]float64{}
		for i, p := range pts {
			on := turtlePoint{X: p.dot(end) / size, Y: (end.X*p.Y - end.Y*p.X) / size}
			for flip := range worst {
				near := math.Inf(1)
				for _, k := range koch {
					near = min(near, math.Hypot(on.X-k.X, on.Y-k.Y))
				}
				if i%3 == 0 {
					worst[flip] = max(worst[flip], near)
				}
				on.Y = -on.Y
			}
		}
		far := min(worst[0], worst[1])
		t.Logf("%d terms are within %.4f of Koch's curve", len(terms), far)
		if far >= last {
			t.Errorf("%d terms are %.4f from Koch's curve, a quarter of them %.4f", len(terms), far, last)
		}
		last = far
	}
	if last > 0.02 {
		t.Errorf("the walk is still %.4f from Koch's curve", last)
	}
}

func TestTurtlePiDigits(t *testing.T) {
	const known = "31415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679"
	if got := piDigits(len(known)); got != known {
		t.Errorf("pi is %s", got)
	}
	// Digits 762 to 767 after the point are six nines (OEIS A048940).
	for i := range 6 {
		if piTerm(762+i) != 9 {
			t.Errorf("digit %d after the point is %d, want 9", 762+i, piTerm(762+i))
		}
	}
	began := time.Now()
	for n := range turtleCapMost {
		piTerm(n)
	}
	t.Logf("every digit CAP can ask for took %v", time.Since(began))
	if piTerm(5000) != int(piDigits(5010)[5000]-'0') {
		t.Error("a digit depends on how many are worked out")
	}
}

// A spirolateral: the naturals mod n+1 are steps of 1 to n, always to the same
// side, and with n = 9 at 90 degrees it closes after four rounds.
func TestTurtleSpirolateral(t *testing.T) {
	var r TurtleRun
	k := TurtleDefaults
	k[0], k[1], k[4], k[10] = 10, 3, 2, turtleStrideSpiral
	n := r.Step(k, 4000, 1, 1, 1, true, nil, func(_, _, _, _ float32) {})
	if !strings.Contains(r.Label(), "closed after 4 pass(es)") || n != 37 {
		t.Errorf("%d points of %q", n, r.Label())
	}
	k[0] = 5 // four turns are a full one, and the round drifts
	r.Step(k, 4000, 1, 1, 1, true, nil, func(_, _, _, _ float32) {})
	if !strings.Contains(r.Label(), "drifts") {
		t.Errorf("steps of 1 to 4 make %q", r.Label())
	}
}

// Played, the walk is one step a note, and stands while none is struck.
func TestTurtlePlayedByTheKeys(t *testing.T) {
	k := TurtleDefaults
	k[1], k[4] = 8, 2
	draw := func(r *TurtleRun) (n int) {
		return r.Step(k, 4000, 1, 1, 1, true, nil, func(_, _, _, _ float32) {})
	}
	var r TurtleRun
	draw(&r)
	if draw(&r) != 0 {
		t.Error("the walk goes on by itself")
	}
	r.Struck([]int{60, 62, 75, 64})
	if n := draw(&r); n != 5 {
		t.Errorf("four notes drew %d points, want 5", n)
	}
	if n := draw(&r); n != 5 {
		t.Errorf("standing, the walk has %d points", n)
	}
}

func TestTurtleWalksOffTheGridHoldStill(t *testing.T) {
	for _, k := range [][11]float32{
		{25, 5, 1, 0, 2, 6, 0, 0, 0, 90, 0},
		{25, 6, 1, 0, 2, 6, 0, 0, 0, 60, 0},
		{10, 0, 1, 0, 2, 0, 0, 0, 0, 72, 0},
	} {
		var r TurtleRun
		var first, now [][4]float32
		var into *[][4]float32
		put := func(x, y, z, tint float32) { *into = append(*into, [4]float32{x, y, z, tint}) }
		into = &first
		r.Step(k, 20000, 0, 1, 1, false, nil, put)
		into = &now
		for range 300 {
			now = now[:0]
			r.Step(k, 20000, 1, 4, 1, true, nil, put)
		}
		lo, hi := [3]float32{9, 9, 9}, [3]float32{-9, -9, -9}
		was, wasHi := lo, hi
		for _, p := range first {
			for a := range 3 {
				was[a], wasHi[a] = min(was[a], p[a]), max(wasHi[a], p[a])
			}
		}
		for _, p := range now {
			for a := range 3 {
				lo[a], hi[a] = min(lo[a], p[a]), max(hi[a], p[a])
			}
		}
		for a := range 3 {
			if absf(lo[a]-was[a]) > 0.03 || absf(hi[a]-wasHi[a]) > 0.03 {
				t.Errorf("%v: the figure went from %v..%v to %v..%v", k, was, wasHi, lo, hi)
				break
			}
		}
	}
}
