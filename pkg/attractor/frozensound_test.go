package attractor

import (
	"math"
	"testing"
)

const frozenTestRate = 48000

// frozenTones is a second of sines at hz, falling with time constant tau.
func frozenTones(tau float64, hz ...float64) []float32 {
	x := make([]float32, frozenTestRate)
	for i := range x {
		t := float64(i) / frozenTestRate
		for _, f := range hz {
			x[i] += float32(0.2 * math.Exp(-t/tau) * math.Sin(2*math.Pi*f*t))
		}
	}
	return x
}

func frozenOf(t *testing.T, x []float32) *FrozenSound {
	t.Helper()
	f, err := FrozenSoundOf(x, x, frozenTestRate)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// TestFrozenRoot finds the note a key is tuned from.
func TestFrozenRoot(t *testing.T) {
	c4 := 261.6256
	for name, c := range map[string]struct {
		x    []float32
		want float64
	}{
		"a tone":         {frozenTones(9, 220), 220},
		"with overtones": {frozenTones(9, 220, 440, 660, 880), 220},
		"a major chord":  {frozenTones(9, c4, c4*math.Exp2(4.0/12), c4*math.Exp2(7.0/12)), c4},
	} {
		if cents := 1200 * math.Log2(frozenOf(t, c.x).Hz/c.want); math.Abs(cents) > 15 {
			t.Errorf("%s: %.1f cents off", name, cents)
		}
	}
	noise, state := make([]float32, frozenTestRate), uint32(1)
	for i := range noise {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		noise[i] = float32(state)/(1<<32) - 0.5
	}
	if hz := frozenOf(t, noise).Hz; hz != frozenPlainHz {
		t.Errorf("noise has the note %v", hz)
	}
}

// TestFrozenLoopIsEven has no step where it goes round, and one loudness all
// the way, also of a sound that was dying away.
func TestFrozenLoopIsEven(t *testing.T) {
	for name, x := range map[string][]float32{
		"held": frozenTones(9, 220, 277.2, 329.6), "dying": frozenTones(0.4, 196, 392),
	} {
		f := frozenOf(t, x)
		n := len(f.Loop)
		within := 0.0
		bend := func(i int) float64 {
			return math.Abs(float64(f.Loop[i%n] - 2*f.Loop[(i+1)%n] + f.Loop[(i+2)%n]))
		}
		for i := range n - 2 {
			within = max(within, bend(i))
		}
		if join := max(bend(n-2), bend(n-1)); join > within*1.05 {
			t.Errorf("%s: bends %v at the join, %v within", name, join, within)
		}
		least, most := math.Inf(1), 0.0
		const parts = 8
		for p := range parts {
			sum := 0.0
			for _, v := range f.Loop[p*n/parts : (p+1)*n/parts] {
				sum += float64(v) * float64(v)
			}
			least, most = min(least, sum), max(most, sum)
		}
		if db := 10 * math.Log10(most/least); db > 2 {
			t.Errorf("%s: its loudness goes up and down by %.1f dB", name, db)
		}
	}
	if _, err := FrozenSoundOf(make([]float32, frozenTestRate), make([]float32, frozenTestRate), frozenTestRate); err == nil {
		t.Error("silence was frozen")
	}
}
