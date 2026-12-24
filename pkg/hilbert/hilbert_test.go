package hilbert

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The line goes through every cell once, each time to a neighbor, from one
// corner to the next one across, and every order runs through the parts of the
// one before in the same order.
func TestTheLineFillsItsCells(t *testing.T) {
	for _, cube := range []bool{false, true} {
		parts, most := 4, OrderMaxSquare
		if cube {
			parts, most = 8, OrderMaxCube
		}
		var before [][3]int
		for order := 1; order <= most; order++ {
			cells := Cells(order, cube)
			side := 1 << order
			seen := map[[3]int]bool{}
			for i, c := range cells {
				if seen[c] || min(c[0], c[1], c[2]) < 0 || max(c[0], c[1], c[2]) >= side {
					t.Fatalf("cube %v, order %d: cell %v at %d", cube, order, c, i)
				}
				seen[c] = true
				if i > 0 {
					p := cells[i-1]
					if d := math.Abs(float64(c[0]-p[0])) + math.Abs(float64(c[1]-p[1])) + math.Abs(float64(c[2]-p[2])); d != 1 {
						t.Fatalf("cube %v, order %d: from %v to %v", cube, order, p, c)
					}
				}
				if before != nil {
					if p := before[i/parts]; p != [3]int{c[0] / 2, c[1] / 2, c[2] / 2} {
						t.Fatalf("cube %v, order %d: cell %d is %v, in the part %v", cube, order, i, c, p)
					}
				}
			}
			if len(seen) != int(math.Pow(float64(parts), float64(order))) {
				t.Errorf("cube %v, order %d: %d cells", cube, order, len(seen))
			}
			if cells[0] != [3]int{} || cells[len(cells)-1] != [3]int{side - 1} {
				t.Errorf("cube %v, order %d: from %v to %v", cube, order, cells[0], cells[len(cells)-1])
			}
			before = cells
		}
	}
}

// Two places on the square's line are no farther apart than the root of six
// times the part of the line between them, the side being 1 (K. Bauman, 2006).
func TestNearPitchesStayNear(t *testing.T) {
	cells := Cells(5, false)
	most := 0.0
	for i, a := range cells {
		for j, b := range cells[:i] {
			dx, dy := float64(a[0]-b[0]), float64(a[1]-b[1])
			most = max(most, (dx*dx+dy*dy)/float64(i-j))
		}
	}
	if most > 6 || most < 5 {
		t.Errorf("the greatest ratio is %v", most)
	}
}

func TestBend(t *testing.T) {
	for _, cube := range []bool{false, true} {
		cells := Cells(3, cube)
		line, half := Bent(cells, 0)
		if half != float64(len(cells)-1)/2 {
			t.Errorf("the straight line is %v long each way", half)
		}
		for i, p := range line {
			if math.Abs(p[1]) > 1e-9 || math.Abs(p[2]) > 1e-9 || math.Abs(p[0]-float64(i)+half) > 1e-9 {
				t.Fatalf("place %d of the straight line is %v", i, p)
			}
		}
		curve, half := Bent(cells, 1)
		if math.Abs(half-3.5) > 1e-9 {
			t.Errorf("the curve is %v each way", half)
		}
		for i, p := range curve {
			for k := range p {
				want := float64(cells[i][k]) - 3.5
				if !cube && k == 2 {
					want = 0
				}
				if math.Abs(p[k]-want) > 1e-9 {
					t.Fatalf("place %d of the curve is %v, its cell %v", i, p, cells[i])
				}
			}
		}
	}
}

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, cube := range []bool{false, true} {
		for order := 1; order <= OrderMaxSquare; order++ {
			for _, bend := range []float64{0, 0.3, 0.7, 1} {
				for _, names := range []bool{false, true} {
					c := NewCurve()
					c.Cube, c.Order, c.Bend, c.Names = cube, order, bend, names
					c.Beam(&path)
					if n := path.Len(); n < 500 || n > 65535 {
						t.Errorf("%d places", n)
					}
					wide := 0.0
					for i := range path.Len() {
						v := path.Vertices[4*i:]
						wide = max(wide, math.Abs(float64(v[0])), math.Abs(float64(v[1])), math.Abs(float64(v[2])))
						if v[3] < 0 || v[3] > 1 {
							t.Fatalf("colored %v", v[3])
						}
					}
					if wide > 1.14*Extent || wide < 0.55*Extent {
						t.Errorf("cube %v, order %d, bend %v: it reaches %v", cube, order, bend, wide)
					}
				}
			}
		}
	}
}

// A note lights its own semitone of the line and no other, and in the square
// each quarter is two octaves.
func TestNotesLightTheirPitch(t *testing.T) {
	for _, key := range []int{24, 60, 69, 119} {
		c := NewCurve()
		for range 30 {
			c.Press([]int{key}, nil)
			c.Advance(1.0 / 60)
		}
		middle := (float64(key-acoustics.NoteLow) + 0.5/acoustics.NoteSteps) / (12 * acoustics.NoteOctaves)
		if l := c.level(middle); l < 0.9 {
			t.Errorf("key %d: its pitch is lit %v", key, l)
		}
		for part := 0.0; part <= 1; part += 0.001 {
			if off := math.Abs(part-middle) * 96; off > 1 && c.level(part) > 0.01 {
				t.Fatalf("key %d: %v semitones off it is lit %v", key, off, c.level(part))
			}
		}
	}
	c := NewCurve()
	c.lay()
	for octave := range acoustics.NoteOctaves {
		p := c.at((float64(octave)+0.5)/acoustics.NoteOctaves, 1)
		if left, low := octave < 4, octave < 2 || octave > 5; (p[0] < 0) != left || (p[1] < 0) != low {
			t.Errorf("octave %d is at %v", octave+1, p)
		}
	}
}

// A sound shows its overtones on the line, and only its note without WHOLE.
func TestTheSoundsOvertones(t *testing.T) {
	const rate = 48000
	saw := make([]float32, rate/2)
	for i := range saw {
		for h := 1; h <= 8; h++ {
			saw[i] += float32(0.2 / float64(h) * math.Sin(2*math.Pi*220*float64(h)*float64(i)/rate))
		}
	}
	for _, whole := range []bool{true, false} {
		c := NewCurve()
		c.Whole = whole
		for i := 0; i+800 <= len(saw); i += 800 {
			c.Hear(saw[i:i+800], rate)
			c.Advance(1.0 / 60)
		}
		at := func(semitones float64) float64 { return c.level((57 - 24 + semitones + 0.5/3) / 96) }
		if at(0) < 0.5 {
			t.Errorf("whole %v: the note is lit %v", whole, at(0))
		}
		if over := at(12); (over > 0.2) != whole {
			t.Errorf("whole %v: its octave is lit %v", whole, over)
		}
	}
}

// The straight line sounds as a triangle, and the sound has no jump.
func TestCycle(t *testing.T) {
	c := NewCurve()
	c.Bend = 0
	for i, p := range c.Cycle().Places {
		if want := 1 - 2*math.Abs(1-2*(float64(i)+0.4375)/soundPlaces); math.Abs(p[0]-want) > 0.01 || p[1] != 0 {
			t.Fatalf("place %d is %v, want %v", i, p, want)
		}
	}
	for order := 1; order <= OrderMaxSquare; order++ {
		c = NewCurve()
		c.Order = order
		places := c.Cycle().Places
		for i, p := range places {
			q := places[(i+1)%len(places)]
			if step := math.Hypot(p[0]-q[0], p[1]-q[1]); step > 0.1 {
				t.Fatalf("order %d: a step of %v", order, step)
			}
		}
	}
}
