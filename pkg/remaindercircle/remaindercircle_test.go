package remaindercircle

import (
	"math"
	"testing"

	"github.com/0magnet/pisano/pkg/pisano"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The Pisano periods of 1 to 24 (OEIS A001175), and the bound 6m, which is
// reached at 10, 50 and 250 alone (P. Freyd and K. Brown, 1992).
func TestPisanoPeriods(t *testing.T) {
	want := []int{1, 3, 8, 6, 20, 24, 16, 12, 24, 60, 10, 24, 28, 48, 40, 24, 36, 24, 18, 60, 16, 30, 48, 24}
	for i, n := range want {
		if p := Remainders(SequenceFibonacci, i+1, 1); !p.Bounded || p.Len() != n {
			t.Errorf("mod %d repeats after %d, not %d", i+1, p.Len(), n)
		}
	}
	for m := 2; m <= ModMax; m++ {
		p := Remainders(SequenceFibonacci, m, 1)
		n, most := p.Len(), m == 10 || m == 50 || m == 250
		if z := p.Zeros(); z != 1 && z != 2 && z != 4 {
			t.Errorf("mod %d has %d zeros", m, z)
		}
		if !p.Bounded || n > 6*m || (n == 6*m) != most {
			t.Errorf("mod %d repeats after %d", m, n)
		}
	}
	for s := range sequences {
		p := Remainders(Sequence(s), ModMax, 1)
		if p.Bounded == (Sequence(s) == SequencePrimes) {
			t.Errorf("%s: repeats is %v", SequenceNames[s], p.Bounded)
		}
	}
}

// Multiplied Fibonacci numbers are pisano's own, and every design has the
// chords that pisano's has.
func TestDesignsArePisanos(t *testing.T) {
	for m := 2; m <= 60; m++ {
		for mul := 1; mul <= 12; mul++ {
			p, own := Remainders(SequenceFibonacci, m, mul), pisano.Compute(pisano.Scaled(mul), m, 0)
			if p.Len() != own.Len() {
				t.Fatalf("mod %d times %d repeats after %d, not %d", m, mul, p.Len(), own.Len())
			}
			design, seen := pisano.Circular(own), map[pisano.Chord]bool{}
			for _, c := range ChordsInOrder(p) {
				if !design.Has(int(c.From), int(c.To)) {
					t.Fatalf("mod %d times %d has %v", m, mul, c)
				}
				seen[pisano.Chord{A: int(min(c.From, c.To)), B: int(max(c.From, c.To))}] = true
			}
			if len(seen) != len(design.Chords) {
				t.Fatalf("mod %d times %d has %d chords of %d", m, mul, len(seen), len(design.Chords))
			}
		}
	}
}

// The natural numbers draw a polygon, and multiplied by 2 a star of five points
// a pentagram.
func TestPolygons(t *testing.T) {
	for i, c := range ChordsInOrder(Remainders(SequenceNaturals, 5, 2)) {
		if c != (Chord{float64(2 * i % 5), float64(2 * (i + 1) % 5)}) {
			t.Errorf("line %d is %v", i, c)
		}
	}
}

// Every chord from a place to k times as far round touches the curve of Touch
// there: the place is on the line, and the curve goes the line's way. At 2 the
// curve is a cardioid and at 3 a nephroid, by their own equations.
func TestChordsTouchTheirCurve(t *testing.T) {
	const near = 1e-5
	for _, k := range []float64{1.5, 2, 2.37, 3, 5, 34} {
		for part := 0.013; part < 1; part += 0.0371 {
			ay, ax := math.Sincos(math.Pi/2 - 2*math.Pi*part)
			by, bx := math.Sincos(math.Pi/2 - 2*math.Pi*part*k)
			x, y := Touch(part, k)
			if off := (x-ax)*(by-ay) - (y-ay)*(bx-ax); math.Abs(off) > 1e-9 {
				t.Errorf("k %v at %v: the place is %v off the line", k, part, off)
			}
			nx, ny := Touch(part+near, k)
			if off := ((nx-x)*(by-ay) - (ny-y)*(bx-ax)) / near; math.Abs(off) > 1e-2*k {
				t.Errorf("k %v at %v: the curve crosses the line, %v", k, part, off)
			}
		}
	}
	for part := 0.0; part < 1; part += 0.01 {
		// About its cusp the cardioid is 1 and the cosine away (its polar equation).
		x, y := Touch(part, 2)
		sin, cos := math.Sincos(2 * math.Pi * part)
		if far := 2.0 / 3 * (1 + cos); math.Hypot(x-far*sin, y+1.0/3-far*cos) > 1e-9 {
			t.Errorf("at %v is %v, %v, off the cardioid", part, x, y)
		}
		// The nephroid is (x²+y²-4a²)³ = 108a⁴y², here with a at 1/4.
		x, y = Touch(part, 3)
		past := x*x + y*y - 0.25
		if off := past*past*past - 108.0/256*y*y; math.Abs(off) > 1e-9 {
			t.Errorf("at %v is %v, %v, off the nephroid", part, x, y)
		}
	}
}

// What is drawn reaches the edge, keeps inside the picture and stands on its
// circle whatever the knobs are.
func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, m := range []int{ModMin, 5, 25, 144, 250, ModMax} {
		for s := SequenceFibonacci; s <= SequenceTimes; s++ {
			for _, lift := range []float64{0, 1} {
				c := NewCircle()
				c.Mod, c.Seq, c.Lift = m, s, lift
				c.Beam(&path)
				if n := path.Len(); n > 9000 {
					t.Errorf("mod %d, %s: %d places", m, SequenceNames[s], n)
				}
				wide := 0.0
				for i := range path.Len() {
					v := path.Vertices[4*i:]
					wide = max(wide, math.Sqrt(float64(v[0]*v[0]+v[1]*v[1]+v[2]*v[2])))
					if v[3] < 0 || v[3] > 1 {
						t.Fatalf("colored %v", v[3])
					}
				}
				if wide > 1.14*Extent || wide < 0.86*Extent {
					t.Errorf("mod %d, %s, lift %v: it reaches %v", m, SequenceNames[s], lift, wide)
				}
			}
		}
	}
}

// The octave is the circle: C lights the chords that start in the first twelfth
// of it, F sharp those from the bottom on, and each note its own.
func TestNotesLightTheirTwelfth(t *testing.T) {
	for _, m := range []int{5, 12, 25, 300} {
		seen := make([]int, m)
		for note := range 12 {
			c := NewCircle()
			c.Mod = m
			c.join()
			c.Listener.Level[note] = 1
			lit := 0
			for n, l := range c.lights() {
				if l == 0 {
					continue
				}
				lit++
				seen[n]++
				if m >= 12 && n*12/m != note {
					t.Errorf("mod %d: note %d lights %d", m, note, n)
				}
			}
			if lit == 0 {
				t.Errorf("mod %d: note %d lights nothing", m, note)
			}
		}
		for n, times := range seen {
			if times == 0 || m >= 12 && times != 1 {
				t.Errorf("mod %d: point %d has %d notes", m, n, times)
			}
		}
	}
}

// With SequenceTimes at 2 the sound is a tone and its octave, half as strong.
func TestTheSoundOfTimesTwo(t *testing.T) {
	c := NewCircle()
	c.Seq = SequenceTimes
	places := c.Cycle().Places
	strength := func(h int) float64 {
		re, im := 0.0, 0.0
		for i, p := range places {
			sin, cos := math.Sincos(2 * math.Pi * float64(h*i) / float64(len(places)))
			re, im = re+p[0]*cos, im+p[0]*sin
		}
		return math.Hypot(re, im)
	}
	if ratio := strength(2) / strength(1); math.Abs(ratio-0.5) > 1e-6 {
		t.Errorf("the octave is %v of the tone", ratio)
	}
	if h := strength(3) / strength(1); h > 1e-9 {
		t.Errorf("there is a third harmonic, %v", h)
	}
}

// Four zeros in a round make a figure with a mirror line and one zero one
// without, as far as this goes: the manual says so.
func TestZerosAndMirrors(t *testing.T) {
	for m := 3; m <= 150; m++ {
		p := Remainders(SequenceFibonacci, m, 1)
		z, mirrored := p.Zeros(), pisano.Circular(p).Symmetric()
		for i, r := range p.Terms {
			if later := p.Terms[(i+len(p.Terms)/2)%len(p.Terms)]; z == 4 && (r+later)%m != 0 {
				t.Fatalf("mod %d: %d is %d half a round on", m, r, later)
			}
		}
		if z == 4 && !mirrored || z == 1 && mirrored {
			t.Errorf("mod %d: %d zeros, a mirror line %v", m, z, mirrored)
		}
	}
}
