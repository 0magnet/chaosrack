package quad

import (
	"math"
	"testing"
)

const rate = 48000

// tones are signals of a tone each, or silence for 0 Hz, from sample from on.
func tones(from, n int, amp float64, hz [Channels]float64) (out [Channels][]float32) {
	for c, f := range hz {
		out[c] = make([]float32, n)
		if f == 0 {
			continue
		}
		for i := range out[c] {
			w := 2 * math.Pi * f * float64(from+i) / rate
			out[c][i] = float32(amp * (math.Sin(w) + 0.3*math.Sin(2*w+1)))
		}
	}
	return out
}

// play draws frames of hz at 60 a second and answers the last one's points.
func play(t *testing.T, q *Embedding, from, frames int, amp float64, hz [Channels]float64) []float32 {
	t.Helper()
	dst := make([]float32, 4*pointsMax)
	n := 0
	for f := range frames {
		q.Push(tones(from+f*rate/60, rate/60, amp, hz))
		n = q.Frame(1.0/60, dst)
	}
	if n < 2 {
		t.Fatal("no figure")
	}
	for i, x := range dst[:4*n] {
		if x != x || math.Abs(float64(x)) > Size/(1-ViewMax) {
			t.Fatalf("value %d is %v", i, x)
		}
	}
	return dst[:4*n]
}

// apart is the mean distance of two figures' points, as a share of Size.
func apart(a, b []float32) float64 {
	n, m, sum := len(a)/4, len(b)/4, 0.0
	const looks = 400
	for i := range looks {
		p, q := a[4*(i*(n-1)/(looks-1)):], b[4*(i*(m-1)/(looks-1)):]
		d := 0.0
		for k := range 3 {
			d += float64(p[k]-q[k]) * float64(p[k]-q[k])
		}
		sum += math.Sqrt(d)
	}
	return sum / looks / Size
}

// chord is a chord of equal temperament on root, a note to a channel.
func chord(root float64, semitones ...int) (hz [Channels]float64) {
	for c, s := range semitones {
		hz[c] = root * math.Pow(2, float64(s)/12)
	}
	return hz
}

func TestOneToneIsARing(t *testing.T) {
	for _, hz := range []float64{55, 261.63, 1046.5} {
		q := New()
		q.View, q.Round = 0, 1
		v := play(t, q, 0, 60, 0.3, chord(hz, 0))
		lo, hi := math.Inf(1), 0.0
		for i := 0; i < len(v); i += 4 {
			w := (2*float64(v[i+3]) - 1) * Size
			r := math.Sqrt(float64(v[i]*v[i]+v[i+1]*v[i+1]+v[i+2]*v[i+2]) + w*w)
			lo, hi = min(lo, r), max(hi, r)
		}
		if lo < 0.75*Size || hi > Size || hi/lo > 1.15 {
			t.Errorf("%v Hz: a ring between %.2f and %.2f, want one radius near %v", hz, lo, hi, Size)
		}
	}
}

func TestAHeldChordStandsStill(t *testing.T) {
	major := chord(261.63, 0, 4, 7)
	q := New()
	was := play(t, q, 0, 60, 0.2, major)
	for f := range 30 {
		now := play(t, q, (60+f)*rate/60, 1, 0.2, major)
		if d := apart(was, now); d > 0.05 {
			t.Fatalf("frame %d moved by %.3f", f, d)
		}
		was = append(was[:0:0], now...)
	}
}

// A note held on is the same figure in every frame, wherever in its turn the
// frame comes and however many samples it brings.
func TestAHeldNoteDoesNotShake(t *testing.T) {
	for _, hz := range []float64{65.41, 130.81, 220, 440, 880} {
		q, from := New(), 0
		dst := make([]float32, 4*pointsMax)
		var was []float32
		for f := range 180 {
			n := []int{800, 768, 896, 640, 896}[f%5]
			q.Push(tones(from, n, 0.2, [Channels]float64{hz, hz, hz, hz}))
			from += n
			now := append([]float32(nil), dst[:4*q.Frame(1.0/60, dst)]...)
			if f > 60 {
				if d := apart(was, now); d > 0.006 {
					t.Fatalf("%.0f Hz moves %.4f of its size in frame %d", hz, d, f)
				}
			}
			was = now
		}
	}
}

func TestAChordIsItsOwnFigureInEveryKeyAndAtEveryMoment(t *testing.T) {
	c := play(t, New(), 0, 60, 0.2, chord(261.63, 0, 4, 7))
	for _, o := range []struct {
		name string
		from int
		amp  float64
		root float64
	}{{"struck later", 12345, 0.2, 261.63}, {"quieter", 0, 0.03, 261.63}, {"in G", 777, 0.2, 196}} {
		if d := apart(c, play(t, New(), o.from, 60, o.amp, chord(o.root, 0, 4, 7))); d > 0.12 {
			t.Errorf("a major chord %s is %.3f from itself", o.name, d)
		}
	}
	for name, s := range map[string][]int{"minor": {0, 3, 7}, "sus4": {0, 5, 7}, "seventh": {0, 4, 7, 10}, "fifth": {0, 7}} {
		if d := apart(c, play(t, New(), 0, 60, 0.2, chord(261.63, s...))); d < 0.2 {
			t.Errorf("a major and a %s chord are only %.3f apart", name, d)
		}
	}
}

func TestSilenceRestsAndNothingComesInRests(t *testing.T) {
	q := New()
	v := play(t, q, 0, 5, 0, [Channels]float64{})
	for i := 0; i < len(v); i += 4 {
		if r := math.Hypot(float64(v[i]), float64(v[i+1])); r > 1e-6 {
			t.Fatalf("in silence a point is %.2g out", r)
		}
	}
	// A chord whose samples stop coming goes to rest rather than freezing.
	play(t, q, 0, 30, 0.3, chord(220, 0, 4, 7))
	dst := make([]float32, 4*pointsMax)
	n := 0
	for range 240 {
		n = q.Frame(1.0/60, dst)
	}
	if d := apart(v, dst[:4*n]); d > 0.05 {
		t.Errorf("with no samples it is %.3f from rest", d)
	}
}

func TestLevelDoesNotMakeItJump(t *testing.T) {
	q, hz := New(), chord(261.63, 0, 4, 7)
	was := play(t, q, 0, 60, 0.3, hz)
	was = append(was[:0:0], was...)
	for f := range 40 {
		now := play(t, q, (60+f)*rate/60, 1, 0.3*math.Pow(0.9, float64(f)), hz)
		if d := apart(was, now); d > 0.12 {
			t.Fatalf("frame %d of a fade moved by %.3f", f, d)
		}
		was = append(was[:0], now...)
	}
}

func TestATwinIsNotAnAxis(t *testing.T) {
	mono := play(t, New(), 0, 60, 0.3, chord(261.63, 0))
	both := play(t, New(), 0, 60, 0.3, [Channels]float64{261.63, 261.63})
	if d := apart(mono, both); d > 0.02 {
		t.Errorf("the same tone on both sides is %.3f from it on one", d)
	}
}

func TestBadSamplesAndSizes(t *testing.T) {
	q := New()
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	q.Push([Channels][]float32{{nan, inf, -inf, 1}, nil, {1, 2}})
	for _, n := range []int{0, 3, 4, 8, 400} {
		dst := make([]float32, n)
		if got := q.Frame(1, dst); 4*got > n {
			t.Errorf("%d points in %d values", got, n)
		}
		for _, x := range dst {
			if x != x {
				t.Fatal("NaN drawn")
			}
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	q := New()
	dst := make([]float32, 4*pointsMax)
	for f := range b.N {
		q.Push(tones(f*800, 800, 0.2, chord(261.63, 0, 4, 7, 10)))
		q.Frame(1.0/60, dst)
	}
}
