package audiosrc

import (
	"math"
	"testing"
)

// limiterChord is a chord whose peaks reach peak, loud for its first half and
// a tenth of that after.
func limiterChord(n int, peak float64) (l, r []float32) {
	l, r = make([]float32, n), make([]float32, n)
	for i := range l {
		t := float64(i) / 48000
		x := (math.Sin(2*math.Pi*220*t) + math.Sin(2*math.Pi*275*t) + math.Sin(2*math.Pi*330*t)) / 3 * peak
		if i > n/2 {
			x /= 10
		}
		l[i], r[i] = float32(x), float32(x/2)
	}
	return l, r
}

func TestLimiterLeavesWhatFitsAlone(t *testing.T) {
	var m Limiter
	l, r := limiterChord(48000, 0.96)
	wl, wr := limiterChord(48000, 0.96)
	m.Limit(l, r, 48000)
	for i := range l {
		if l[i] != wl[i] || r[i] != wr[i] {
			t.Fatalf("sample %d is %v, %v, was %v, %v", i, l[i], r[i], wl[i], wr[i])
		}
	}
}

// A chord that peaks over full scale comes out under it with its two sides in
// proportion, its wave turned down and not cut, and at its own level again
// once the loud part is over.
func TestLimiterTurnsPeaksDown(t *testing.T) {
	var m Limiter
	l, r := limiterChord(8*48000, 1.7)
	wl, _ := limiterChord(8*48000, 1.7)
	for from := 0; from < len(l); from += 480 {
		m.Limit(l[from:from+480], r[from:from+480], 48000)
	}
	least, most := 1.0, 0.0
	for i := range l {
		if math.Abs(float64(l[i])) > LimiterTop+1e-6 {
			t.Fatalf("sample %d is %v", i, l[i])
		}
		if math.Abs(float64(l[i]-2*r[i])) > 1e-6 {
			t.Fatalf("sample %d: %v left, %v right", i, l[i], r[i])
		}
		if i > 48000 && i < 4*48000 && math.Abs(float64(wl[i])) > 0.1 {
			g := float64(l[i] / wl[i])
			least, most = min(least, g), max(most, g)
		}
	}
	if most/least > 1.12 {
		t.Errorf("the gain moves between %.3f and %.3f in a steady chord", least, most)
	}
	if last := len(l) - 1; l[last] != wl[last] {
		t.Errorf("it ends at %v, the sound at %v", l[last], wl[last])
	}
}

// A sample that is no sound is silence, and the sound after it as loud as ever.
func TestTheLimiterForgetsASampleThatIsNoSound(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e30} {
		l, r := []float32{0.5, float32(bad), 0.5}, []float32{0.5, 0.5, 0.5}
		var m Limiter
		m.Limit(l, r, 48000)
		if l[0] != 0.5 || l[1] != 0 || r[1] != 0 || l[2] != 0.5 || r[2] != 0.5 {
			t.Errorf("around %g the limiter gives %v and %v", bad, l, r)
		}
	}
}
