package padic

import (
	"math"
	"testing"
)

func TestSizes(t *testing.T) {
	for _, c := range []struct {
		n, p int
		want float64
	}{
		{0, 2, 0}, {1, 2, 1}, {6, 2, 0.5}, {64, 2, 1.0 / 64}, {-12, 2, 0.25}, {1 << 20, 2, 1.0 / (1 << 20)},
		{18, 3, 1.0 / 9}, {64, 3, 1}, {50, 5, 1.0 / 25}, {98, 7, 1.0 / 49},
	} {
		if got := Size(c.n, c.p); math.Abs(got-c.want) > 1e-15 {
			t.Errorf("the size of %d by %d is %v, not %v", c.n, c.p, got, c.want)
		}
	}
}

// walked is how many branches lie between leaves m and n, climbed a fork at a
// time: a number's branch at each level is its remainder.
func walked(m, n, p, levels int) int {
	steps := 0
	for k := levels; m%Power(p, k) != n%Power(p, k); k-- {
		steps += 2
	}
	return steps
}

// The tree's distances are the p-adic ones, and of any three numbers the two
// farthest apart are equally far (the strong triangle inequality).
func TestTreeDistances(t *testing.T) {
	for _, p := range Primes {
		levels := min(levelsMax[p], 5)
		count := min(Power(p, levels), 125)
		for m := range count {
			for n := range count {
				got := Steps(m, n, p, levels)
				if want := walked(m, n, p, levels); got != want {
					t.Fatalf("%d and %d are %d branches apart by %d, not %d", m, n, got, p, want)
				}
				// Two branches fewer is p times as close.
				if m != n && math.Abs(Size(m-n, p)-math.Pow(float64(p), float64(got)/2-float64(levels))) > 1e-12 {
					t.Fatalf("%d and %d: %d branches, but a distance of %v", m, n, got, Size(m-n, p))
				}
				k := (m*7 + n*3) % count
				if a, b, c := got, Steps(n, k, p, levels), Steps(m, k, p, levels); a > max(b, c) {
					t.Fatalf("%d, %d and %d: %d, %d, %d", m, n, k, a, b, c)
				}
			}
		}
	}
}

// Octaves are factors of 2, fifths of 3, major thirds of 5.
func TestKeyNumbers(t *testing.T) {
	for key, want := range map[int]int{60: 16, 64: 20, 67: 24, 70: 28, 72: 32, 84: 64, 48: 8, 36: 4, 24: 2, 12: 1, 0: 1, 69: 27, 57: 27, 62: 18, 50: 9, 38: 9} {
		if got := KeyNumber(key); got != want {
			t.Errorf("key %d is %d, not %d", key, got, want)
		}
	}
	for key := 60; key < 108; key++ {
		if KeyNumber(key+12) != 2*KeyNumber(key) {
			t.Errorf("an octave over key %d is not twice its number", key)
		}
		// Within a third of a semitone of the harmonic it is called.
		if cents := 1200*math.Log2(float64(KeyNumber(key))/16) - 100*float64(key-60); math.Abs(cents) > 33 {
			t.Errorf("key %d is %.0f cents from harmonic %d", key, cents, KeyNumber(key))
		}
	}
	for i, key := range []int{60, 67, 62, 69} { // C G D A
		if v := Valuation(KeyNumber(key), 3, 9); v != i {
			t.Errorf("fifth %d has %d factors of 3", i, v)
		}
	}
	for i, key := range []int{60, 64, 68} { // C E G sharp
		if v := Valuation(KeyNumber(key), 5, 9); v != i {
			t.Errorf("third %d has %d factors of 5", i, v)
		}
	}
}

func tones(from, n int, keys ...int) []float32 {
	x := make([]float32, n)
	for _, k := range keys {
		hz := 440 * math.Pow(2, float64(k-69)/12)
		for i := range x {
			x[i] += float32(0.15 * math.Sin(2*math.Pi*hz*float64(from+i)/48000))
		}
	}
	return x
}

// A chord lights its own numbers and no others.
func TestNotesLightNumbers(t *testing.T) {
	tree := NewTree()
	for f := range 60 {
		tree.Hear(tones(f*800, 800, 60, 64, 79), 48000)
		tree.Advance(1.0 / 60)
	}
	want := map[int]bool{16: true, 20: true, 48: true}
	for n, lit := range tree.lit {
		if want[n] != (lit > 0.5) {
			t.Errorf("%d is lit %.2f", n, lit)
		}
	}
}

// Every setting draws within reach, and all of it.
func TestTreeStaysInReach(t *testing.T) {
	for _, prime := range Primes {
		for levels := 1; levels <= 8; levels++ {
			for _, solid := range []bool{false, true} {
				for _, slide := range []float64{0, 0.4, 1} {
					tree := NewTree()
					tree.Prime, tree.Levels, tree.Solid, tree.Slide, tree.Move = prime, levels, solid, slide, 0
					s := tree.Surface()
					_, _, count := tree.size()
					if len(s.Verts)/5 < 16*count || len(s.Verts)/5 > 60000 {
						t.Errorf("%d, %d levels: %d vertices of %d numbers", prime, levels, len(s.Verts)/5, count)
					}
					for i := 0; i < len(s.Verts); i += 5 {
						if x, y := float64(s.Verts[i]), float64(s.Verts[i+1]); !(math.Abs(x) < Extent*1.2 && math.Abs(y) < Extent*1.25) {
							t.Fatalf("%d, %d levels, solid %v, slide %v: a point at %v, %v", prime, levels, solid, slide, x, y)
						}
					}
				}
			}
		}
	}
}

func BenchmarkTree(b *testing.B) {
	tree := NewTree()
	tree.Levels = 8
	for b.Loop() {
		tree.Advance(1e-3)
		tree.Surface()
	}
}

// Through a full turn 0 and the notes sounding keep their names, and no name
// covers another, on the native rack or the page.
func TestNamesKeepApartThroughATurn(t *testing.T) {
	for _, prime := range Primes {
		for _, solid := range []bool{false, true} {
			for _, slide := range []float64{0.5, 1} {
				tree := NewTree()
				tree.Prime, tree.Solid, tree.Slide, tree.Move = prime, solid, slide, 0
				tree.Surface()
				_, _, count := tree.size()
				held := []int{0, 16 % count, 20 % count, 24 % count}
				written, moved := 0, 0
				const frames = 150 // 30 seconds, a turn at 12 degrees a second
				slots := map[int]int{}
				for range frames {
					for _, n := range held[1:] {
						tree.lit[n] = 1
					}
					tree.Advance(0.2)
					for _, n := range held[1:] {
						tree.lit[n] = 1
					}
					tree.Surface()
					shown := map[int]bool{}
					for i, a := range tree.written {
						shown[a.number] = true
						if was, ok := slots[a.number]; ok && was != tree.places[a.number].slot {
							moved++
						}
						slots[a.number] = tree.places[a.number].slot
						for _, b := range tree.written[:i] {
							if !a.box.apart(b.box, 0) {
								t.Fatalf("%d, solid %v, slide %v: %d's name is over %d's", prime, solid, slide, a.number, b.number)
							}
						}
					}
					for _, n := range held {
						if !shown[n] {
							t.Fatalf("%d, solid %v, slide %v: %d has no name", prime, solid, slide, n)
						}
					}
					written += len(tree.written)
				}

				t.Logf("%d, solid %v, slide %v: %d names, %d moves", prime, solid, slide, written/frames, moved)
				if moved > frames/2 {
					t.Errorf("%d, solid %v, slide %v: names moved %d times in a turn", prime, solid, slide, moved)
				}
			}
		}
	}
}
