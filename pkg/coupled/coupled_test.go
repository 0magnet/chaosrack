package coupled

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/wander"
)

// growth is how fast a small gap between two like copies of flow grows, per
// unit of the flow's own time, at a coupling of k: the transverse Lyapunov
// exponent. It is measured on the running pair, the gap pulled back to its
// size every tenth of a turn.
func growth(flow int, k float64, mutual bool, turns int) float64 {
	const size = 1e-7
	p := &Pair{}
	p.Set(Settings{Flow: flow})
	p.set.Mutual, p.set.Mismatch, p.set.Couple = mutual, 0, k
	p.Advance(30)
	p.at[1] = p.at[0]
	p.at[1][0] += size
	sum, n := 0.0, 0
	for i := range turns * 10 {
		p.Advance(0.1)
		var d float64
		for j := range 3 {
			d += (p.at[1][j] - p.at[0][j]) * (p.at[1][j] - p.at[0][j])
		}
		d = math.Sqrt(d)
		if i >= 100 {
			sum += math.Log(d / size)
			n++
		}
		for j := range 3 {
			p.at[1][j] = p.at[0][j] + (p.at[1][j]-p.at[0][j])*size/d
		}
	}
	return sum / (float64(n) * 0.1 * wander.Flows[flow].Turn())
}

func TestThresholdIsTheExponent(t *testing.T) {
	for i, f := range wander.Flows {
		free := growth(i, 0, false, 20000)
		t.Logf("%-10s exponent %.4f", f.Key, free)
		if math.Abs(free-Exponents[i]) > 0.02*Exponents[i] {
			t.Errorf("%s: the exponent is %.4f, and is written down as %.4f", f.Key, free, Exponents[i])
		}
	}
}

// Below the threshold a small gap grows and above it it closes, whether one
// listens or both do.
func TestGapClosesPastTheThreshold(t *testing.T) {
	for i, f := range wander.Flows {
		for _, mutual := range []bool{false, true} {
			below, above := growth(i, 0.9, mutual, 4000), growth(i, 1.1, mutual, 4000)
			t.Logf("%-10s mutual %-5v  at 0.9 %+.4f  at 1.1 %+.4f", f.Key, mutual, below, above)
			if below <= 0 || above >= 0 {
				t.Errorf("%s, mutual %v: the gap grows at %.4f below the threshold and %.4f above it", f.Key, mutual, below, above)
			}
		}
	}
}

// apartOver is the mean and the most of how far apart p is over turns.
func apartOver(p *Pair, turns int) (mean, most float64) {
	for range turns * 4 {
		p.Advance(0.25)
		mean += p.Apart()
		most = max(most, p.Apart())
	}
	return mean / float64(turns*4), most
}

// Two of every flow go their own ways with no coupling, fall into step with
// it, and part again when it is let go: at the least mismatch too.
func TestInStepAndApartAgain(t *testing.T) {
	for i, f := range wander.Flows {
		for _, mutual := range []bool{false, true} {
			p := &Pair{}
			s := Settings{Flow: i, Mutual: mutual, Mismatch: MismatchLeast}
			p.Set(s)
			free, _ := apartOver(p, 200)
			s.Couple = 1.5
			p.Set(s)
			p.Advance(100)
			mean, most := apartOver(p, 1000)
			p.Advance(20000) // however long they are held together
			s.Couple = 0
			p.Set(s)
			turns := 0
			for ; p.Apart() < free/2 && turns < 1000; turns++ {
				p.Advance(1)
			}
			again, _ := apartOver(p, 200)
			t.Logf("%-10s mutual %-5v  free %.3f  in step %.6f, at most %.6f  parted in %d turns  then %.3f", f.Key, mutual, free, mean, most, turns, again)
			if free < 0.1 || most > 0.01 || turns > 100 || again < 0.1 {
				t.Errorf("%s, mutual %v: %.3f apart free, %.4f in step, parted in %d turns, %.3f after", f.Key, mutual, free, most, turns, again)
			}
		}
	}
}

// Nudged as far as the knob goes, at any coupling, the two stay on the
// attractor, and what is seen and heard of them never jumps.
func TestNudgesDoNotJump(t *testing.T) {
	const slice = 1.0 / 512
	for i, f := range wander.Flows {
		for _, couple := range []float64{0, 0.7, 2} {
			p := &Pair{}
			s := Settings{Flow: i, Couple: couple, Mismatch: 0.1, Mutual: true}
			p.Set(s)
			fastest, lost := 0.0, 0
			_, was := p.Across()
			for n := range 200 * 512 {
				if n%5000 == 0 {
					s.Nudge = 1 - s.Nudge
					p.Set(s)
				}
				left := p.left
				p.Advance(slice)
				if p.left > left {
					lost++
				}
				_, now := p.Across()
				fastest = max(fastest, math.Abs(now-was))
				if was = now; !(math.Abs(now) < 2) {
					t.Fatalf("%s at %v goes to %v", f.Key, couple, now)
				}
			}
			t.Logf("%-10s at %.1f  moves %.3f at most in 1/512 turn, brought back %d times", f.Key, couple, fastest, lost)
			if fastest > 0.1 {
				t.Errorf("%s at %v moves %.3f in 1/512 turn", f.Key, couple, fastest)
			}
		}
	}
}

// The two stay within the camera's reach.
func TestPlacesStayInBounds(t *testing.T) {
	for i, f := range wander.Flows {
		p := &Pair{}
		p.Set(Settings{Flow: i, Couple: 1, Mismatch: MismatchMost})
		for range 20000 {
			p.Advance(0.1)
			for _, at := range p.Places() {
				if r := math.Sqrt(at[0]*at[0] + at[1]*at[1] + at[2]*at[2]); !(r <= 1.5) {
					t.Fatalf("%s reaches %v", f.Key, r)
				}
			}
		}
	}
}

// Two Lorenz flows that both listen can come to rest instead of falling into
// step, each in a wing of its own, as the manual says. Let go and nudged, they
// run again.
func TestBothCanHoldEachOtherStill(t *testing.T) {
	moves := func(p *Pair, turns int) float64 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for range turns * 32 {
			p.Advance(1.0 / 32)
			x, _ := p.Across()
			lo, hi = min(lo, x), max(hi, x)
		}
		return hi - lo
	}
	held := 0
	for try := range 30 {
		set := Settings{Mutual: true, Mismatch: 0.1}
		var p Pair
		p.Set(set)
		p.Advance(20 + 3.7*float64(try))
		set.Couple = 1.8
		p.Set(set)
		p.Advance(60)
		if p.Apart() < 0.1 {
			continue
		}
		held++
		x1, x2 := p.Across()
		if still := moves(&p, 4); still > 0.01 || math.Abs(x1+x2) > 0.02 {
			t.Errorf("held apart at %.2f and %.2f, moving by %.3f", x1, x2, still)
		}
		set.Couple, set.Nudge = 0, 1
		p.Set(set)
		p.Advance(40)
		if m := moves(&p, 10); m < 0.5 {
			t.Errorf("let go and nudged, x moves by only %.3f", m)
		}
	}
	if held == 0 {
		t.Error("no pair of 30 came to rest")
	}
}
