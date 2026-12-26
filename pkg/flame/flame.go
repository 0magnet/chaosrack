// Package flame draws fractal flames: several maps of the plane, one of them
// picked at random at every step, and the places the point comes to counted cell
// by cell and shown by the logarithm of the count.
//
// It is written from Scott Draves and Erik Reckase, "The Fractal Flame
// Algorithm" (2003, last revised November 2008), whose sections are named where
// something is theirs: the chaos game (2), variations (3), log density (4), color
// (5), gamma and vibrancy (6), symmetry (7) and filtering (8).
package flame

import "math"

// Pose is an affine map by what it does, in this order: it makes the plane Wide
// and High times as large, leans it by Lean, turns it by Turn degrees and moves it
// by X and Y. Two poses are blended part by part, so a map on its way from one to
// the other turns and does not collapse.
type Pose struct{ Turn, Wide, High, Lean, X, Y float64 }

// Map is one of a flame's functions, F of section 3: the pose, and the blend of
// variations that follows it.
type Map struct {
	Pose
	// Weight is how often it is picked, beside the others' (section 2).
	Weight float64
	// Color is its place on the palette, 0 to 1 (section 5).
	Color float64
	Blend Blend
}

// Blend is how much of each variation a map ends in, v of section 3.
type Blend [variationCount]float64

// Form is a flame: its maps, and the middle and the size of what is seen of it,
// how far it is from the middle to the picture's top.
type Form struct {
	Name string
	Maps []Map
	// Round is how many ways it is symmetric by itself, 0 as good as 1.
	Round      int
	X, Y, Size float64
}

// Shape is a flame as the knobs have it.
type Shape struct {
	// Form is one of Forms, and Morph how far it is on its way to the next.
	Form  int
	Morph float64
	// Bend is how much of every map's blend is given to Variation, 0 to 1.
	Variation Variation
	Bend      float64
	// Apart is how far the maps are moved, 1 as the form has it, and Turn how many
	// degrees each is turned.
	Apart, Turn float64
	// Symmetry is how many times the flame is repeated round the plane's middle.
	Symmetry int
}

// SymmetryMax is the most a Shape is repeated, and ApartMin and ApartMax the ends of
// Apart: at 0 the maps all have one place that stays, and many a flame is a dot.
const (
	SymmetryMax = 12
	ApartMin    = 0.2
	ApartMax    = 2
)

// ShapeDefault is the first form as it is.
func ShapeDefault() Shape { return Shape{Apart: 1, Symmetry: 1} }

// term is one variation of a blend.
type term struct {
	v    Variation
	much float64
}

// step is a map ready to be run.
type step struct {
	below            float64 // picked by a number below this and not below the one before
	a, b, c, d, e, f float64
	color            float64
	terms            []term
}

// game is a flame ready to be run: the chaos game of section 2.
type game struct {
	steps []step
	// turns are the sines and cosines of the repeats of the two forms it is between,
	// and part how often one of the second's is picked. None are for no repeat.
	turns  [2][][2]float64
	part   float64
	rounds [2]int  // how many ways each is symmetric by itself, from 1
	times  int     // and how many times the knob repeats either
	x, y   float64 // the middle of the picture
	scale  float64 // and how much larger it is than the plane
}

// blendMaps are the maps of a on their way to b's. A map that only one of them has
// comes in with its weight from nothing (section 2).
func blendMaps(a, b []Map, part float64) []Map {
	out := make([]Map, max(len(a), len(b)))
	for i := range out {
		p, q := a[min(i, len(a)-1)], b[min(i, len(b)-1)]
		if i >= len(a) {
			p = q
			p.Weight = 0
		} else if i >= len(b) {
			q = p
			q.Weight = 0
		}
		// The short way round.
		q.Turn = p.Turn + math.Remainder(q.Turn-p.Turn, 360)
		out[i] = Map{
			Pose: Pose{
				Turn: mix(p.Turn, q.Turn, part),
				Wide: mix(p.Wide, q.Wide, part), High: mix(p.High, q.High, part), Lean: mix(p.Lean, q.Lean, part),
				X: mix(p.X, q.X, part), Y: mix(p.Y, q.Y, part),
			},
			Weight: mix(p.Weight, q.Weight, part), Color: mix(p.Color, q.Color, part),
		}
		for v := range out[i].Blend {
			out[i].Blend[v] = mix(p.Blend[v], q.Blend[v], part)
		}
	}
	return out
}

func mix(a, b, part float64) float64 { return a + (b-a)*part }

// stepOf is m ready to be run, bent and turned and moved as s has it.
func stepOf(m Map, s Shape) step {
	st := step{color: m.Color}
	sine, cosine := math.Sincos((m.Turn + s.Turn) * math.Pi / 180)
	// The rotation after the lean after the sizes.
	st.a, st.b, st.c = cosine*m.Wide, (cosine*m.Lean-sine)*m.High, m.X*s.Apart
	st.d, st.e, st.f = sine*m.Wide, (sine*m.Lean+cosine)*m.High, m.Y*s.Apart
	bend := min(max(s.Bend, 0), 1)
	for v, much := range m.Blend {
		much *= 1 - bend
		if Variation(v) == s.Variation {
			much += bend
		}
		if much != 0 {
			st.terms = append(st.terms, term{Variation(v), much})
		}
	}
	return st
}

// gameOf is the game that draws s.
func gameOf(s Shape) game {
	at := min(max(s.Form, 0), len(Forms)-1)
	return gameBetween(Forms[at], Forms[(at+1)%len(Forms)], s)
}

// gameBetween is the game that draws a on its way to b as s has it.
func gameBetween(a, b Form, s Shape) game {
	part := min(max(s.Morph, 0), 1)
	g := game{x: mix(a.X, b.X, part), y: mix(a.Y, b.Y, part), scale: 1 / mix(a.Size, b.Size, part)}
	whole := 0.0 // the weight of the maps so far
	for _, m := range blendMaps(a.Maps, b.Maps, part) {
		if m.Weight > 0 {
			whole += m.Weight
			st := stepOf(m, s)
			st.below = whole
			g.steps = append(g.steps, st)
		}
	}
	for i := range g.steps {
		g.steps[i].below /= whole
	}
	g.steps[len(g.steps)-1].below = 2 // the last takes what rounding left
	times := min(max(s.Symmetry, 1), SymmetryMax)
	g.part, g.times, g.rounds = part, times, [2]int{max(a.Round, 1), max(b.Round, 1)}
	if times > 1 || g.rounds != [2]int{1, 1} {
		g.turns = [2][][2]float64{turnsOf(g.rounds[0], times), turnsOf(g.rounds[1], times)}
	}
	return g
}

// turnsOf are the turns by round parts of a circle, each again by times parts.
func turnsOf(round, times int) (out [][2]float64) {
	for i := range round * times {
		sine, cosine := math.Sincos(2 * math.Pi * (float64(i%round)/float64(round) + float64(i/round)/float64(times)))
		out = append(out, [2]float64{sine, cosine})
	}
	return out
}

// walker is the point the game moves, its color, and the numbers it is given.
type walker struct {
	x, y, color float64
	chance      uint64
	dropped     int // iterations still to drop
}

// Section 2: the first twenty iterations are not drawn. farAway is where a point
// is taken to have run off, and starts again.
const (
	walkerDropped = 20
	farAway       = 1e8
)

// walkerSeed is where the numbers begin, the same for every flame: the same knobs
// make the same picture, and knobs a little apart one a little apart.
const walkerSeed = 0x9e3779b97f4a7c15

func newWalker() walker {
	w := walker{chance: walkerSeed}
	w.begin()
	return w
}

// random is the next number, by Sebastiano Vigna's splitmix64, in the public domain.
func (w *walker) random() uint64 {
	w.chance += 0x9e3779b97f4a7c15
	z := w.chance
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// begin puts the point at random in the square from -1 to 1 (section 2).
func (w *walker) begin() {
	r := w.random()
	w.x, w.y = float64(r&0xffff)/0x8000-1, float64(r>>16&0xffff)/0x8000-1
	w.color, w.dropped = float64(r>>32&0xffff)/0x10000, walkerDropped
}

// next takes the point through one map picked at random.
func (w *walker) next(g *game) {
	r := w.random()
	pick := float64(r>>32) / (1 << 32)
	i := 0
	for pick >= g.steps[i].below {
		i++
	}
	s := &g.steps[i]
	px, py := s.a*w.x+s.b*w.y+s.c, s.d*w.x+s.e*w.y+s.f
	x, y := 0.0, 0.0
	for _, t := range s.terms {
		vx, vy := px, py
		if t.v != Linear {
			vx, vy = t.v.at(px, py, r&1 != 0)
		}
		x += t.much * vx
		y += t.much * vy
	}
	w.color = (w.color + s.color) / 2 // section 5
	if turns := g.turns[0]; turns != nil {
		// Section 7 has a map for every turn. One picked after each map draws the same
		// flame, every repeat as bright, and wastes no step on standing still.
		if float64(r>>17&0x7fff) < g.part*0x8000 {
			turns = g.turns[1]
		}
		t := &turns[(r>>1&0xffff)*uint64(len(turns))>>16]
		x, y = x*t[1]-y*t[0], x*t[0]+y*t[1]
	}
	w.x, w.y = x, y
	if !(math.Abs(x) < farAway && math.Abs(y) < farAway) {
		w.begin()
	}
}

// MapCount is how many maps draw s.
func MapCount(s Shape) int { return len(gameOf(s).steps) }
