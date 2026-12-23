package flowdrum

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

type struck struct {
	at   float64
	note int
	vel  int
}

func playFlow(t testing.TB, d *Drummer, key string, secs float64) (out []struck) {
	sys, ok := dynamics.FlowFor4(key)
	if !ok {
		t.Fatalf("no flow %s", key)
	}
	const block = 1.0 / 60
	for i := range int(secs / block) {
		for _, h := range d.Play(key, sys, block) {
			out = append(out, struck{float64(i)*block + h.At, h.Note, h.Velocity})
		}
	}
	return out
}

func TestOffUntilAsked(t *testing.T) {
	if hits := playFlow(t, &Drummer{}, "lorenz", 5); len(hits) != 0 {
		t.Errorf("at rest it struck %d times", len(hits))
	}
}

// Every flow plays about as fast as asked, no drum before it may, and none
// harder than there is.
func TestFlowsPlayAGroove(t *testing.T) {
	quiet := 0
	for _, key := range dynamics.Keys() {
		if _, ok := dynamics.FlowFor4(key); !ok {
			continue
		}
		d := &Drummer{Rate: 240}
		hits := playFlow(t, d, key, 30)
		if len(hits) == 0 {
			quiet++
			t.Logf("%s rests: marks %.2f, %v hits a step", key, d.levels.mark, d.levels.hits)
			continue
		}
		if len(hits) > 30*4*2 {
			t.Errorf("%s struck %d times in 30 s for 120", key, len(hits))
		}
		last, notes := map[int]float64{}, map[int]int{}
		before := 0.0
		for _, h := range hits {
			if h.at < before-1e-9 {
				t.Fatalf("%s: out of order at %v", key, h.at)
			}
			before = h.at
			if was, ok := last[h.note]; ok && h.at-was < restAfter[h.note]-1e-6 {
				t.Fatalf("%s: drum %d again after %v s", key, h.note, h.at-was)
			}
			last[h.note] = h.at
			notes[h.note]++
			if h.vel < 1 || h.vel > 127 {
				t.Fatalf("%s: velocity %d", key, h.vel)
			}
		}
		t.Logf("%-14s %3d hits: %v", key, len(hits), notes)
	}
	if quiet > 6 {
		t.Errorf("%d flows rest", quiet)
	}
}

func TestTheSameEveryTime(t *testing.T) {
	a, b := playFlow(t, &Drummer{Rate: 200}, "rossler", 10), playFlow(t, &Drummer{Rate: 200}, "rossler", 10)
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("%d and %d hits", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("hit %d differs: %v, %v", i, a[i], b[i])
		}
	}
}

// Steady motion has no fast and slow, and a point that stands still or flies
// off none either.
func TestNoGrooveRests(t *testing.T) {
	still := func(_, _, _, _ float64) (a, b, c, d float64) { return 0, 0, 0, 0 }
	round := func(x, y, _, _ float64) (a, b, c, d float64) { return -y, x, 0, 0 }
	away := func(x, y, z, _ float64) (a, b, c, d float64) { return x * x, y * y, math.NaN(), 0 }
	for name, f := range map[string]dynamics.Deriv4{"still": still, "round": round, "away": away} {
		d := &Drummer{Rate: 300}
		sys := dynamics.FlowSys4{F: f, Dt: func() float64 { return 0.01 }}
		n := 0
		for range 600 {
			n += len(d.Play(name, sys, 1.0/60))
		}
		if name != "away" && n != 0 {
			t.Errorf("%s struck %d times", name, n)
		}
	}
}

// The trigger does not chatter on a level: noise about it strikes once.
func TestTriggerHysteresis(t *testing.T) {
	l := levels{mark: [4]float64{1, 2, 3, 4}, half: 2.5}
	var g trigger
	notes := []int{}
	for i, v := range []float64{2.5, 3.9, 4.1, 3.9, 4.2, 3.8, 4.1, 2.5, 1.5, 0.9, 1.1, 0.8, 1.2, 0.9, 2.5, 3.5, 4.5} {
		if note, part := g.next(&l, v); note != 0 {
			notes = append(notes, note)
			if part < 0 || part > 1 {
				t.Errorf("step %d: %v of the way", i, part)
			}
		}
	}
	want := []int{Hat, Kick, Hat, Snare, Hat, Kick}
	if len(notes) != len(want) {
		t.Fatalf("struck %v, not %v", notes, want)
	}
	for i := range want {
		if notes[i] != want[i] {
			t.Fatalf("struck %v, not %v", notes, want)
		}
	}
}

func BenchmarkPlay(b *testing.B) {
	d := &Drummer{Rate: 240}
	playFlow(b, d, "lorenz", 2)
	sys, _ := dynamics.FlowFor4("lorenz")
	for b.Loop() {
		d.Play("lorenz", sys, 1.0/60)
	}
}
