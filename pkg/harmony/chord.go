package harmony

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The chord helper: one key plays a chord of a key, and the torus marks the
// chords that follow well.

// Scale is a key: its tonic and whether it is minor, the natural one.
type Scale struct {
	Tonic int
	Minor bool
}

var scaleSteps = [2][7]int{{0, 2, 4, 5, 7, 9, 11}, {0, 2, 3, 5, 7, 8, 10}}

func (s Scale) steps() *[7]int {
	if s.Minor {
		return &scaleSteps[1]
	}
	return &scaleSteps[0]
}

func classOf(n int) int { return (n%Classes + Classes) % Classes }

// Degree is the scale's degree that note n is on, the tonic 0, or -1.
func (s Scale) Degree(n int) int { return slices.Index(s.steps()[:], classOf(n-s.Tonic)) }

// Snap is the note of the scale at or next below MIDI key n.
func (s Scale) Snap(n int) int {
	for s.Degree(n) < 0 {
		n--
	}
	return n
}

// Chord is the chord key n plays: so many notes of the scale, every other one
// from n up.
func (s Scale) Chord(n, notes int) []int {
	n = s.Snap(n)
	out := make([]int, notes)
	steps, d := s.steps(), s.Degree(n)
	for i := range out {
		out[i] = n - steps[d] + steps[(d+2*i)%7] + Classes*((d+2*i)/7)
	}
	return out
}

// Triad is a major or a minor chord, a triangle of the torus.
type Triad struct {
	Root  int
	Minor bool
}

func (c Triad) third() int {
	if c.Minor {
		return 3
	}
	return 4
}

// Voiced is the chord as MIDI keys, its root low and the rest in the octave
// from G below middle C, so that a chord goes to its neighbor by small steps.
// Of four notes, the seventh is the scale's where it has one.
func (c Triad) Voiced(s Scale, notes int) []int {
	const bass, upper = 40, 55
	in := func(low, class int) int { return low + classOf(class-low) }
	out := []int{in(bass, c.Root), in(upper, c.Root), in(upper, c.Root+c.third()), in(upper, c.Root+7)}
	if notes > 3 {
		seventh := c.Root + 10
		if s.Degree(seventh) < 0 && s.Degree(seventh+1) >= 0 {
			seventh++
		}
		out = append(out, in(upper, seventh))
	}
	return out
}

// followers are the degrees that go well after each of the scale's, the best
// first, as the maps of tonal harmony have them (Kostka and Payne, Tonal
// Harmony, chapter 7), leaving out the diminished chord, which is no triangle.
var followers = [2][7][]int{
	{{3, 4, 5}, {4}, {5, 3}, {4, 0, 1}, {0, 5}, {1, 3, 4}, {0}},
	{{3, 4, 5}, {4}, {5, 3}, {4, 0, 6}, {0, 5}, {2, 3, 6}, {2, 0}},
}

// Next is the chords of the scale that follow c well, or, after one that is
// not of it, those a single note away, and the tonic's where there are none.
func (s Scale) Next(c Triad) []Triad {
	mode := 0
	if s.Minor {
		mode = 1
	}
	var out []Triad
	if d, ok := s.has(c); ok {
		for _, next := range followers[mode][d] {
			out = append(out, s.triad(next))
		}
		return out
	}
	for _, n := range c.neighbors() {
		if _, ok := s.has(n); ok {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		out = append(out, s.triad(0))
	}
	return out
}

// has reports whether c is a chord of the scale, on degree d.
func (s Scale) has(c Triad) (d int, ok bool) {
	d = s.Degree(c.Root)
	return d, d >= 0 && s.triad(d) == c && s.Degree(c.Root+7) >= 0
}

// triad is the chord on degree d.
func (s Scale) triad(d int) Triad {
	root := s.Tonic + s.steps()[d]
	return Triad{classOf(root), s.Degree(root+4) < 0}
}

// neighbors are the three triangles across c's edges, two notes the same.
func (c Triad) neighbors() [3]Triad {
	if c.Minor {
		return [3]Triad{{c.Root, false}, {classOf(c.Root + 3), false}, {classOf(c.Root + 8), false}}
	}
	return [3]Triad{{c.Root, true}, {classOf(c.Root + 9), true}, {classOf(c.Root + 4), true}}
}

// ChordHand is the keys a hand holds down and the chords they became.
type ChordHand struct{ held map[int][]int }

// Down is key n pressed for notes, and Up the notes to let go with it: those
// no other key holds.
func (h *ChordHand) Down(n int, notes []int) {
	if h.held == nil {
		h.held = map[int][]int{}
	}
	h.held[n] = notes
}

// Up lets key n go. A key it does not know is a note of its own.
func (h *ChordHand) Up(n int) []int {
	notes, ok := h.held[n]
	if !ok {
		return []int{n}
	}
	delete(h.held, n)
	return slices.DeleteFunc(notes, func(m int) bool {
		for _, others := range h.held {
			if slices.Contains(others, m) {
				return true
			}
		}
		return false
	})
}

// Holds reports whether key n is down.
func (h *ChordHand) Holds(n int) bool { return h.held[n] != nil }

// Is reports whether key n is down for just these notes, or for none.
func (h *ChordHand) Is(n int, notes []int) bool { return slices.Equal(h.held[n], notes) }

// Clear lets every key go.
func (h *ChordHand) Clear() { clear(h.held) }

// KeyChord is the torus's chord helper as its knobs set it.
type KeyChord struct {
	Notes int // to a chord, 0 for the one key alone
	Scale Scale
	Walk  bool // the pointer plays the triangles
}

// On reports whether the torus marks the chords to go to.
func (h KeyChord) On() bool { return h.Notes > 0 || h.Walk }

// follow notes the chord that has settled, for the marks.
func (t *Torus) follow() {
	on := &t.Listener.chord
	low := -1
	if t.Listener.Lowest >= 0 {
		low = classOf(t.Listener.Lowest)
	}
	for i := range Classes {
		root := classOf(max(low, 0) + i) // the lowest note's own chord first
		for _, minor := range [2]bool{false, true} {
			c := Triad{root, minor}
			if on[root] && on[classOf(root+c.third())] && on[classOf(root+7)] {
				t.last, t.lastKnown = c, true
				return
			}
		}
	}
}

// corners are the places of chord c's notes.
func (c Triad) corners() [3][2]float64 {
	at, mid := placeOf(c.Root), intervals[c.edge()].step
	return [3][2]float64{at, {at[0] + mid[0], at[1] + mid[1]}, {at[0] - 1, at[1] + 1}}
}

// edge is which of intervals the chord's third is.
func (c Triad) edge() int {
	if c.Minor {
		return 0
	}
	return 1
}

func (c Triad) notes() [3]int {
	return [3]int{c.Root, classOf(c.Root + c.third()), classOf(c.Root + 7)}
}

// shrunk is corners drawn in to size of the triangle about its middle.
func shrunk(corners [3][2]float64, size float64) [3][2]float64 {
	for axis := range 2 {
		mid := (corners[0][axis] + corners[1][axis] + corners[2][axis]) / 3
		for i := range corners {
			corners[i][axis] = mid + (corners[i][axis]-mid)*size
		}
	}
	return corners
}

// marks are the chords to mark now: those that follow the last, or the tonic's
// before there is one.
func (t *Torus) marks() []Triad {
	switch {
	case !t.Keyed.On():
		return nil
	case !t.lastKnown:
		return []Triad{t.Keyed.Scale.triad(0)}
	}
	return t.Keyed.Scale.Next(t.last)
}

// markSize is how large a mark is beside the triangle it stands in.
const markSize = 0.3

// marksBeam draws a small triangle in each chord that follows well.
func (t *Torus) marksBeam(path *beampath.Path) {
	for _, c := range t.marks() {
		corners, notes := shrunk(c.corners(), markSize), c.notes()
		for range 2 { // twice round, to stand out from the net
			for i := range 3 {
				a, b := corners[i], corners[(i+1)%3]
				t.stretch(path, a, [2]float64{b[0] - a[0], b[1] - a[1]}, notes[i], notes[(i+1)%3], markLight, 0, 0, 0.006, i == 0)
			}
		}
	}
}

const markLight = 1.5

// TriadAt is the triangle seen at x, y, where project is a point's place on
// the screen, y down, and how near it is.
func (t *Torus) TriadAt(project func(p [3]float64) (x, y, near float64), x, y float64) (Triad, bool) {
	const round, over = 96, 54 // steps of the search, a sixteenth of a triangle's side
	best, bestNear, found := [2]float64{}, math.Inf(-1), false
	midX, midY, _ := project([3]float64{})
	reach := 0.0
	for axis := range 3 {
		var p [3]float64
		p[axis] = Size
		px, py, _ := project(p)
		reach = max(reach, 0.06*math.Hypot(px-midX, py-midY))
	}
	for i := range round {
		for j := range over {
			at := [2]float64{(float64(i) + 0.5) * ringSteps / round, (float64(j) + 0.5) * tubeSteps / over}
			px, py, near := project(t.at(at, 0))
			if math.Hypot(px-x, py-y) > reach {
				continue
			}
			// The side seen is the nearest there, and on it the place under
			// the pointer.
			score := near - math.Hypot(px-x, py-y)/reach*Size*0.25
			if score > bestNear {
				best, bestNear, found = at, score, true
			}
		}
	}
	if !found {
		return Triad{}, false
	}
	return triadOver(best), true
}

// triadOver is the triangle that place is in.
func triadOver(place [2]float64) Triad {
	right, low := math.Ceil(place[0]), math.Floor(place[1])
	root := classOf(9*int(right) + 4*int(low))
	return Triad{root, right-place[0] > place[1]-low}
}

// marksRibbon is the marks on the solid torus.
func (t *Torus) marksRibbon() {
	for _, c := range t.marks() {
		corners := shrunk(c.corners(), markSize)
		for i := range 3 {
			t.ribbon(corners[i], corners[(i+1)%3], 0.04, 0.02, tilePath, 0.9, 0.9)
		}
	}
}
