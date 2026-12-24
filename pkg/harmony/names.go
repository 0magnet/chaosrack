package harmony

import "math"

// The notes' names on the torus, in rows of the picture under the tiles: a
// disc each, its letters drawn with a round pen.
const (
	nameSide  = 96
	namesWide = 6
	namesHigh = Classes / namesWide * nameSide
)

var noteNames = [Classes]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// NoteName is the name of note c of the octave, C first.
func NoteName(c int) string { return noteNames[c] }

// letterStrokes are the pen's ways through each letter, in a box 1 wide and
// 1.4 high, y down.
var letterStrokes = map[byte][][][2]float64{
	'A': {{{0, 1.4}, {0.5, 0}, {1, 1.4}}, {{0.18, 0.92}, {0.82, 0.92}}},
	'B': {
		{{0, 0}, {0, 1.4}},
		append(append([][2]float64{{0, 0}}, bow(0.58, 0.34, 0.34, 0.34, -90, 90)...), [2]float64{0, 0.68}),
		append(append([][2]float64{{0, 0.68}}, bow(0.6, 1.04, 0.4, 0.36, -90, 90)...), [2]float64{0, 1.4}),
	},
	'C': {bow(0.54, 0.7, 0.54, 0.7, -42, -318)},
	'D': {append(append([][2]float64{{0, 1.4}, {0, 0}}, bow(0.36, 0.7, 0.64, 0.7, -90, 90)...), [2]float64{0, 1.4})},
	'E': {{{0.92, 0}, {0, 0}, {0, 1.4}, {0.92, 1.4}}, {{0, 0.68}, {0.76, 0.68}}},
	'F': {{{0.92, 0}, {0, 0}, {0, 1.4}}, {{0, 0.68}, {0.76, 0.68}}},
	'G': {append(bow(0.54, 0.7, 0.54, 0.7, -42, -345), [2]float64{1.06, 0.76}, [2]float64{0.6, 0.76})},
	'#': {
		{{0.34, 0.2}, {0.2, 1.2}}, {{0.76, 0.2}, {0.62, 1.2}},
		{{0.08, 0.5}, {0.94, 0.5}}, {{0.02, 0.9}, {0.88, 0.9}},
	},
}

// bow is an arc about x, y of radii rx and ry, from one angle to another in
// degrees, 0 to the right and 90 down.
func bow(x, y, rx, ry, from, to float64) (out [][2]float64) {
	const parts = 20
	for k := range parts + 1 {
		s, c := math.Sincos((from + (to-from)*float64(k)/parts) * math.Pi / 180)
		out = append(out, [2]float64{x + rx*c, y + ry*s})
	}
	return out
}

// nameInks are how much of each pixel of a note's disc its name covers, row by
// row, made when first drawn.
var nameInks [Classes][]float64

// nameInk is note p's.
func nameInk(p int) []float64 {
	if nameInks[p] != nil {
		return nameInks[p]
	}
	const (
		pen   = 0.12 // half the pen's width, in letters' widths
		apart = 1.5  // from one letter to the next
	)
	text := noteNames[p]
	letter := nameSide * 0.42 // the pixels to a letter's width
	if len(text) > 1 {
		letter = nameSide * 0.3
	}
	left := nameSide/2 - (float64(len(text)-1)*apart+1)*letter/2
	top := nameSide/2 - 0.7*letter
	ink := make([]float64, nameSide*nameSide)
	for y := range nameSide {
		for x := range nameSide {
			near := math.Inf(1)
			for i := range len(text) {
				at := [2]float64{(float64(x)+0.5-left)/letter - float64(i)*apart, (float64(y) + 0.5 - top) / letter}
				for _, way := range letterStrokes[text[i]] {
					for k := 1; k < len(way); k++ {
						near = min(near, awayFrom(at, way[k-1], way[k]))
					}
				}
			}
			ink[y*nameSide+x] = min(max((pen-near)*letter+0.5, 0), 1)
		}
	}
	nameInks[p] = ink
	return ink
}

// awayFrom is how far p is from the line a to b.
func awayFrom(p, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	k := min(max(((p[0]-a[0])*dx+(p[1]-a[1])*dy)/max(dx*dx+dy*dy, 1e-12), 0), 1)
	return math.Hypot(p[0]-a[0]-k*dx, p[1]-a[1]-k*dy)
}

// nameAt is the picture's place in note p's disc, x and y from 0 to 1 across
// and down it.
func nameAt(p int, x, y float64) (u, v float32) {
	px := float64(p%namesWide*nameSide) + 1 + x*(nameSide-2)
	py := float64(tilesHigh*tile+p/namesWide*nameSide) + 1 + y*(nameSide-2)
	return float32(px / picWide), float32(1 - py/picHigh)
}

// name paints note p's disc, lit by level.
func (t *Torus) name(p int, color [3]float64, level float64, put func(x, y int, c [3]float64)) {
	ink := nameInk(p)
	pen := 0.95 * (1 - level) // light on an unlit note, dark on a lit one
	for y := range nameSide {
		for x := range nameSide {
			r := math.Hypot(float64(x)+0.5-nameSide/2, float64(y)+0.5-nameSide/2) / (nameSide / 2)
			covered := 0.0
			if t.Names {
				covered = ink[y*nameSide+x]
			}
			var c [3]float64
			for a := range c {
				c[a] = color[a]*(0.22+0.78*level) + 0.3*level*max(1-r, 0)
				c[a] += (pen - c[a]) * covered
			}
			put(p%namesWide*nameSide+x, tilesHigh*tile+p/namesWide*nameSide+y, c)
		}
	}
}

// NoteNames are all twelve, C first.
func NoteNames() []string { return noteNames[:] }
