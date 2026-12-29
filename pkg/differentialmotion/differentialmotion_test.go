package differentialmotion

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// Whitney's listing for Column B: A = 360*STEP*POINT degrees counterclockwise,
// and POINT/NPOINTS of the radius out (Digital Harmony, chapter XII).
func TestPlacesAreWhitneysListing(t *testing.T) {
	const count = 60
	for _, step := range []float64{0, 1.0 / 60, 1.0 / 8, 0.37, 1} {
		p := Pattern{Count: count, Round: step, Spread: 1}
		for point := 1; point <= count; point++ {
			a := 360 * step * float64(point) * math.Pi / 180
			r := float64(point) / count
			if x, y := p.Place(float64(point)); !near(x, r*math.Cos(a)) || !near(y, r*math.Sin(a)) {
				t.Fatalf("step %v: point %d is at %v, %v", step, point, x, y)
			}
		}
	}
}

// At p/q of a round the dots stand in q arms, evenly round.
func TestFractionsAreStars(t *testing.T) {
	for arms := 1; arms <= 16; arms++ {
		for over := 1; over < max(arms, 2); over++ {
			a, b := arms, over
			for b > 0 {
				a, b = b, a%b
			}
			if a != 1 {
				continue
			}
			p := Pattern{Count: 48, Round: float64(over) / float64(arms), Spread: 1}
			at := map[int]bool{}
			for k := 1; k <= p.Count; k++ {
				turned := p.Turned(float64(k)) * float64(arms)
				if !near(turned, math.Round(turned)) {
					t.Fatalf("%d/%d: dot %d is on no arm", over, arms, k)
				}
				at[int(math.Round(turned))%arms] = true
			}
			if len(at) != arms || p.Arms() != arms {
				t.Errorf("%d/%d: %d arms, and the readout says %d", over, arms, len(at), p.Arms())
			}
		}
	}
	if n := (Pattern{Count: 48, Round: (math.Sqrt(5) - 1) / 2}).Arms(); n != 13 {
		t.Errorf("the golden ratio has %d arms, and not the Fibonacci number 13", n)
	}
}

// The second half of a round is the first in a mirror, backward.
func TestTheRoundIsItsOwnMirror(t *testing.T) {
	for _, round := range []float64{0.1, 0.335, 0.49} {
		for lobes := range 4 {
			a := Pattern{Count: 48, Round: round, Spread: 0.7, Lobes: lobes}
			b := a
			b.Round = 1 - round
			for k := 1; k <= a.Count; k++ {
				ax, ay := a.Place(float64(k))
				bx, by := b.Place(float64(k))
				if !near(ax, bx) || !near(ay, -by) {
					t.Fatalf("round %v, %d lobes: dot %d is no mirror image", round, lobes, k)
				}
			}
		}
	}
}

// On one circle the lobes put every dot on the rose r = cos(m*angle).
func TestLobesAreARose(t *testing.T) {
	p := Pattern{Count: 90, Round: 0.217, Lobes: 3}
	for k := 1; k <= p.Count; k++ {
		x, y := p.Place(float64(k))
		// The rose of three lobes, r = cos 3a, times r cubed.
		if r2 := x*x + y*y; math.Abs(r2*r2-(x*x*x-3*x*y*y)) > 1e-9 {
			t.Fatalf("dot %d is off the rose", k)
		}
	}
}

// In a whole round dot k comes to the line k times, however the round is cut,
// forward and back.
func TestDotKCrossesKTimes(t *testing.T) {
	for _, steps := range []int{97, 360, 1000} {
		for _, back := range []bool{false, true} {
			p := Pattern{Count: 48}
			times := map[int]int{}
			for i := range steps {
				from, to := float64(i)/float64(steps), float64(i+1)/float64(steps)
				if back {
					from, to = 1-from, 1-to
				}
				for _, c := range p.Crossings(from, to) {
					times[c.Speed]++
					on := float64(c.Speed) * (from + c.Part*(to-from))
					if math.Abs(on-math.Round(on)) > 1e-6 {
						t.Fatalf("dot %d plays %v of a round off the line", c.Speed, on)
					}
				}
			}
			for k := 1; k <= p.Count; k++ {
				if times[k] != k {
					t.Errorf("%d steps, back %v: dot %d crosses %d times", steps, back, k, times[k])
				}
			}
		}
	}
}

// All the dots are on one screw: as high as they have turned.
func TestDotsAreOnAScrew(t *testing.T) {
	d := NewDots()
	d.Round, d.Lift, d.Spread = 0.21, 1, 0
	p := d.Now()
	low, high := d.at(p, 1), d.at(p, float64(p.Count))
	turns := (float64(p.Count) - 1) * d.Round
	for k := 1; k <= p.Count; k++ {
		at := d.at(p, float64(k))
		part := (at[2] - low[2]) / (high[2] - low[2])
		angle := 2 * math.Pi * (d.Round + turns*part)
		if !near(at[0], radius*math.Cos(angle)) || !near(at[1], radius*math.Sin(angle)) {
			t.Fatalf("dot %d is off the screw", k)
		}
	}
}

func TestScales(t *testing.T) {
	for _, c := range []struct {
		scale      Scale
		speed, key int
	}{
		{ScaleChromatic, 1, 36}, {ScaleChromatic, 48, 83}, {ScaleMajor, 8, 48}, {ScaleMajor, 3, 40},
		{ScaleMinor, 3, 39}, {ScalePentatonic, 6, 48}, {ScalePentatonic, 5, 45},
	} {
		if got := c.scale.Note(c.speed, 36); got != c.key {
			t.Errorf("%s: dot %d has key %d, not %d", ScaleNames[c.scale], c.speed, got, c.key)
		}
	}
	for s := range ScaleNames {
		for k := 1; k <= DotsMax; k++ {
			if n := Scale(s).Note(k, 72); n < 21 || n > 108 {
				t.Errorf("dot %d has key %d, off the keyboard", k, n)
			}
		}
	}
}

// played runs d for a time and answers its notes and how many frames had more
// than one call's worth.
func played(d *Dots, seconds float64) (out []Strike) {
	const frame = 1.0 / 60
	for range int(seconds / frame) {
		d.Advance(frame)
		out = append(out, d.NotesStruck()...)
	}
	return out
}

// It stands still and is silent until RUN and PLAY are turned, and a place
// gone to at once is no crossing.
func TestNothingPlaysByItself(t *testing.T) {
	d := NewDots()
	d.Round = 0.335
	d.Scale = ScaleChromatic
	if n := played(d, 5); len(n) != 0 || d.Now().Round != 0.335 {
		t.Errorf("at RUN 0 it plays %d notes and goes to %v", len(n), d.Now().Round)
	}
	d.Round = 0.7
	if n := played(d, 1); len(n) != 0 {
		t.Errorf("another place plays %d notes", len(n))
	}
	d.Scale, d.Run = ScaleOff, 2
	if n := played(d, 5); len(n) != 0 {
		t.Errorf("with PLAY off it plays %d notes", len(n))
	}
	d.Scale = ScaleChromatic
	d.Advance(0)
	d.Advance(3)
	if n := d.NotesStruck(); len(n) != 0 {
		t.Errorf("a pause plays %d notes", len(n))
	}
}

// A round at the Music Box's pace, three minutes, plays each dot as often as it
// crosses, but for the frames in which very many do.
func TestARoundPlaysEveryDot(t *testing.T) {
	d := NewDots()
	d.Scale, d.Run = ScaleChromatic, 1.0/3
	times := map[int]int{}
	for _, s := range played(d, 180.5) {
		times[s.Key]++
		if s.Wait < 0 || s.Wait > 1.0/60 || s.Level <= 0 || s.Level > 1 {
			t.Fatalf("a strike %+v", s)
		}
	}
	for k := 1; k <= d.Count; k++ {
		if n := times[35+k]; n > k+1 || n < k-3 {
			t.Errorf("dot %d plays %d times", k, n)
		}
	}
}

// Every knob that draws changes the picture.
func TestKnobsAreFelt(t *testing.T) {
	picture := func(turn func(*Dots)) (sum float64) {
		d := NewDots()
		d.Round = 0.335
		turn(d)
		d.Advance(1.0 / 60)
		d.Advance(1.0 / 60)
		var p beampath.Path
		d.Beam(&p)
		for i, v := range p.Vertices {
			sum += float64(v) * float64(i%7+1)
		}
		for _, v := range p.Lights {
			sum += float64(v)
		}
		return sum
	}
	rest := picture(func(*Dots) {})
	for name, turn := range map[string]func(*Dots){
		"dots":   func(d *Dots) { d.Count++ },
		"phase":  func(d *Dots) { d.Round += 0.0005 },
		"run":    func(d *Dots) { d.Run = 1 },
		"spread": func(d *Dots) { d.Spread = 0.99 },
		"lobes":  func(d *Dots) { d.Lobes = 1 },
		"lift":   func(d *Dots) { d.Lift = 0.01 },
		"lines":  func(d *Dots) { d.Join = JoinLines },
		"curve":  func(d *Dots) { d.Join = JoinCurve },
	} {
		if math.Abs(picture(turn)-rest) < 1e-3 {
			t.Errorf("%s changes nothing", name)
		}
	}
}

// The sound is kept until the pattern moves, and is fit to play with every dot
// in one place.
func TestCycle(t *testing.T) {
	d := NewDots()
	d.Round, d.Spread = 0, 0
	for _, p := range d.Cycle().Places {
		for _, v := range p {
			if math.IsNaN(v) || math.Abs(v) > 1 {
				t.Fatalf("a place at %v", p)
			}
		}
	}
	d.Round = 0.25
	a := d.Cycle()
	if b := d.Cycle(); &a.Places[0] != &b.Places[0] || len(a.Places) != 48 || a.Hz != cycleHz {
		t.Errorf("%d places at %v Hz", len(a.Places), a.Hz)
	}
}

// The most dots with the longest curve, in under a tenth of a 60 fps frame.
func BenchmarkBeam(b *testing.B) {
	d := NewDots()
	d.Count, d.Round, d.Lift, d.Join = DotsMax, 0.99, 1, JoinCurve
	var p beampath.Path
	for b.Loop() {
		d.Advance(1.0 / 60)
		d.Beam(&p)
	}
}
