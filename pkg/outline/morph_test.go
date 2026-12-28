package outline

import (
	"math"
	"math/cmplx"
	"testing"
)

// cycleTurned is c begun at of the way round, and gone round backwards.
func cycleTurned(c *Cycle, at float64, back bool) *Cycle {
	out := &Cycle{Note: c.Note, Harmonics: make([][3]complex128, len(c.Harmonics))}
	for k, h := range c.Harmonics {
		for a, x := range h {
			x *= cmplx.Rect(1, 2*math.Pi*float64(k+1)*at)
			if back {
				x = cmplx.Conj(x)
			}
			out.Harmonics[k][a] = x
		}
	}
	return out
}

// cycleRepeated is c gone round times times in one cycle, which sounds the same.
func cycleRepeated(c *Cycle, times int) *Cycle {
	out := &Cycle{Note: max(c.Note, 1) * times, Harmonics: make([][3]complex128, times*len(c.Harmonics))}
	for k, h := range c.Harmonics {
		out.Harmonics[(k+1)*times-1] = h
	}
	return out
}

// cycleBetween is the blend of a and b, both gone round once for every turn of
// a note of the same Note.
func cycleBetween(a, b *Cycle, morph float64) *Cycle {
	shared := a.Note * b.Note
	a, b = cycleRepeated(a, shared/a.Note), cycleRepeated(b, shared/b.Note)
	out := &Cycle{Note: shared, Harmonics: make([][3]complex128, max(len(a.Harmonics), len(b.Harmonics)))}
	for i, c := range []*Cycle{a, b} {
		share := []float64{1 - morph, morph}[i]
		for k, h := range c.Harmonics {
			for axis, x := range h {
				out.Harmonics[k][axis] += x * complex(share, 0)
			}
		}
	}
	return out
}

// cyclesApart is the furthest any place of a is from b's, of a's reach.
func cyclesApart(a, b *Cycle) float64 {
	far, reach := 0.0, 0.0
	for i := range 500 {
		t := float64(i) / 500
		p := a.At(t)
		far, reach = max(far, distance(p, b.At(t))), max(reach, distance(p, Point{}))
	}
	return far / reach
}

// An outline that is another one begun elsewhere, gone round the other way or
// larger, comes to lie on it all the way round.
func TestTowardFindsTheSameOutline(t *testing.T) {
	c := testStar(t)
	for k := range c.Harmonics {
		c.Harmonics[k][0] += complex(0, 0.2/float64((k+1)*(k+1))) // of no symmetry
	}
	for _, back := range []bool{false, true} {
		for _, at := range []float64{0, 0.13, 0.5, 0.8771} {
			b := cycleTurned(c, at, back)
			for k := range b.Harmonics {
				for a := range b.Harmonics[k] {
					b.Harmonics[k][a] *= 3
				}
			}
			for _, times := range []int{1, 4} {
				got := cycleRepeated(b, times).Toward(c)
				if far := cyclesApart(cycleRepeated(c, times), got); far > 1e-6 {
					t.Errorf("begun at %v, backwards %v, %d times round: %v apart", at, back, times, far)
				}
			}
		}
	}
}

// Between two that have a lot in common nothing goes thin: the way there has
// no less in it than the two have on average.
func TestTheMiddleIsNotThin(t *testing.T) {
	square, _ := CyclePolygon([]Point{{1, 1, 0}, {-1, 1, 0}, {-1, -1, 0}, {1, -1, 0}})
	round := CycleSampled(circle(200))
	worst := cycleTurned(round, 0.5, false)
	power := func(c *Cycle) float64 { l := c.Loudness(); return l.whole() }
	if thin := power(cycleBetween(square, worst, 0.5)); thin > 0.2*power(square) {
		t.Fatalf("half a turn off the middle has %v, and is no test", thin/power(square))
	}
	for _, back := range []bool{false, true} {
		b := cycleTurned(worst, 0.1, back).Toward(square)
		if left := power(cycleBetween(square, b, 0.5)) / power(square); left < 0.98 {
			t.Errorf("backwards %v: the middle has %v of the power", back, left)
		}
	}
}

// The sound at each place of MORPH is the blend of the two curves, leveled as
// any other outline is, whether or not their notes go round alike often. At 0
// it is the first one's to the last bits.
func TestMorphSoundsTheCurveBetween(t *testing.T) {
	chord := &Cycle{Note: 4, Harmonics: make([][3]complex128, 12)}
	for i, k := range []int{4, 5, 6, 8} {
		chord.Harmonics[k-1] = [3]complex128{cmplx.Rect(1, float64(i)), cmplx.Rect(1, 2-float64(i)), 0.3}
	}
	square, _ := CyclePolygon([]Point{{1, 1, 0}, {-1, 1, 0}, {-1, -1, 0}, {1, -1, 0}})
	turn := [3][3]float64{{0.8, 0, 0.6}, {0, 1, 0}, {-0.6, 0, 0.8}}
	for _, k := range []struct {
		name string
		a, b *Cycle
	}{{"square to star", square, testStar(t)}, {"star to chord", testStar(t), chord}, {"chord to square", chord, square}} {
		b := k.b.Toward(k.a)
		for _, morph := range []float64{0, 0.25, 0.5, 0.75, 1} {
			at := make([]float64, 800)
			for i := range at {
				at[i] = morph
			}
			play := func(w *Wave) (l, r []float64) {
				s := NewSound(testRate)
				s.WaveSet(w)
				s.TurnSet(turn)
				s.MorphSet(at)
				return soundPlay(s, 110, 9600, nil)
			}
			l, r := play(NewWavePair(k.a, b))
			l1, r1 := play(NewWave(cycleBetween(k.a, b, morph)))
			far := 0.0
			for i := range l {
				far = max(far, math.Abs(l[i]-l1[i]), math.Abs(r[i]-r1[i]))
			}
			if far > 0.004 { // of a sine of height 1, the tables being cut elsewhere
				t.Errorf("%s at %v: %v off the blend", k.name, morph, far)
			}
			if morph != 0 {
				continue
			}
			l1, r1 = play(NewWave(k.a))
			for i := range l {
				if math.Abs(l[i]-l1[i])+math.Abs(r[i]-r1[i]) > 1e-12 {
					t.Fatalf("%s at 0: %v, and alone %v", k.name, l[i], l1[i])
				}
			}
		}
	}
}

// Moved as fast as an LFO can, MORPH neither clicks nor changes how loud it is.
func TestMorphMovesWithoutAClick(t *testing.T) {
	a := CycleSampled(circle(200))
	b := testStar(t).Toward(a)
	s := NewSound(testRate)
	s.WaveSet(NewWavePair(a, b))
	at, n := make([]float64, 800), 0
	left, right := soundPlay(s, 220, 2*testRate, func(int) {
		for i := range at {
			at[i] = 0.5 - 0.5*math.Cos(2*math.Pi*5*float64(n)/testRate)
			n++
		}
		s.MorphSet(at)
	})
	alone := NewSound(testRate)
	alone.WaveSet(NewWave(b))
	l1, _ := soundPlay(alone, 220, 9600, nil)
	bend := func(x []float64) (most float64) {
		for i := 2; i < len(x); i++ {
			most = max(most, math.Abs(x[i]-2*x[i-1]+x[i-2]))
		}
		return most
	}
	if moved, still := bend(left), bend(l1); moved > 1.05*still {
		t.Errorf("moving it bends by %v, the star by %v", moved, still)
	}
	least, most := math.Inf(1), 0.0
	for from := 0; from+2400 <= len(left); from += 2400 {
		sum := 0.0
		for i := from; i < from+2400; i++ {
			sum += left[i]*left[i] + right[i]*right[i]
		}
		least, most = min(least, sum), max(most, sum)
	}
	if db := 10 * math.Log10(most/least); db > 1.5 {
		t.Errorf("its power moves by %.2f dB on the way", db)
	} else {
		t.Logf("%.2f dB", db)
	}
}

func TestTwoFrozenOutlinesInOneText(t *testing.T) {
	for _, k := range [][3]string{{"a", "b", "a~b"}, {"a", "", "a"}, {"", "b", "~b"}, {"", "", ""}} {
		if got := CodeJoin(k[0], k[1]); got != k[2] {
			t.Errorf("%q and %q are %q", k[0], k[1], got)
		}
		if from, to := CodeSplit(k[2]); from != k[0] || to != k[1] {
			t.Errorf("%q is %q and %q", k[2], from, to)
		}
	}
}
