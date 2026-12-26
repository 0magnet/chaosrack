package implicit

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// With one level everywhere a rippled surface is the still one, whatever the
// shape and the cut.
func TestAnEvenLevelIsTheStillSurface(t *testing.T) {
	var r Rippled
	for form := range NumPeriodic {
		for cut := range NumCuts {
			s := PeriodicShape{Shape: Shape{Form: form, Cut: cut, Lines: 12, Level: 0.21}, Cells: 1.5, Morph: 0.3}
			if cut == CutBlock {
				s.Wall, s.Level, s.Across = 0.2, -0.2, [3]float64{4, 5, 6}
			}
			still := Periodic(s)
			got := r.Lines(s, func(float64) float64 { return s.Level })
			if len(still.Indices) == 0 || !slices.Equal(still.Indices, got.Indices) || !verticesNear(still, got) {
				t.Errorf("%s cut to a %s: %d lines still and %d rippled, or not in the same places", PeriodicNames[form], CutNames[cut], len(still.Indices)/2, len(got.Indices)/2)
			}
		}
	}
}

func verticesNear(a, b geom.Lines) bool {
	return slices.EqualFunc(a.Vertices, b.Vertices, func(x, y float32) bool { return math.Abs(float64(x-y)) < 1e-4 })
}

// A sound's rings are of its loudness, bass or voice, and go out at the speed
// they are read at. Silence leaves none.
func TestLoudnessKeepsWhatWasHeard(t *testing.T) {
	const rate = 48000
	for _, hz := range []float64{55, 220, 900} {
		var l Loudness
		burst := make([]float32, rate/10)
		for i := range burst {
			burst[i] = 0.2 * float32(math.Sin(2*math.Pi*hz*float64(i)/rate))
		}
		l.Hear(burst, rate)
		l.Hear(make([]float32, rate/2), rate)
		if at := l.At(0.55); at < 0.8 {
			t.Errorf("a burst at %v Hz half a second ago reads %.2f", hz, at)
		}
		if now := l.At(0); now > 0.05 {
			t.Errorf("a burst at %v Hz still reads %.2f half a second after", hz, now)
		}
		for range 300 {
			l.Advance(1. / 60)
		}
		for ago := 0.0; ago < 3; ago += 0.1 {
			if v := l.At(ago); v > 0.001 {
				t.Fatalf("five seconds of silence after %v Hz leave %.3f at %.1f s", hz, v, ago)
			}
		}
	}
}

// CHORD's ratios are the periods' along the three axes, and CELLS their size.
func TestAcrossKeepsTheSize(t *testing.T) {
	c := PeriodicShape{Cells: 1.5, Across: [3]float64{4, 5, 6}}.cellsAcross()
	if math.Abs(c[1]/c[0]-1.25) > 1e-9 || math.Abs(c[2]/c[0]-1.5) > 1e-9 || math.Abs(c[0]*c[1]*c[2]-1.5*1.5*1.5) > 1e-9 {
		t.Errorf("4:5:6 at 1.5 is %v", c)
	}
}

// A drawing made every frame has far fewer than sixteen milliseconds, on the
// page as natively.
func BenchmarkRippled(b *testing.B) {
	for _, c := range []struct {
		name string
		s    PeriodicShape
	}{
		{"opening", PeriodicShape{Shape: Shape{Lines: 18}, Cells: 1.5}},
		{"block", PeriodicShape{Shape: Shape{Lines: 18, Cut: CutBlock}, Cells: 2}},
		{"ball", PeriodicShape{Shape: Shape{Lines: 24, Cut: CutBall}, Cells: 2}},
		{"most", PeriodicShape{Shape: Shape{Lines: 40, Form: Neovius}, Cells: 4, Wall: 0.2}},
	} {
		for _, kept := range []bool{true, false} {
			b.Run(c.name+map[bool]string{true: "/kept", false: "/anew"}[kept], func(b *testing.B) {
				var r Rippled
				n := 0
				for i := range b.N {
					if !kept {
						r = Rippled{}
					}
					n = len(r.Lines(c.s, func(d float64) float64 { return 0.3 * math.Sin(4*d-float64(i)/10) }).Indices) / 2
				}
				b.ReportMetric(float64(n), "lines")
			})
		}
	}
}
