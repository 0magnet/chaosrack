package harmony

import "math"

// The notes' names on the torus, in rows of the picture under the tiles: a
// disc each, in letters five dots by seven.
const (
	nameSide  = 42
	nameDot   = 3 // the pixels to a letter's dot
	namesWide = 6
	namesHigh = Classes / namesWide * nameSide
)

var noteNames = [Classes]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// NoteName is the name of note c of the octave, C first.
func NoteName(c int) string { return noteNames[c] }

var letters = map[byte][7]uint8{
	'A': {0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'B': {0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110},
	'C': {0b01110, 0b10001, 0b10000, 0b10000, 0b10000, 0b10001, 0b01110},
	'D': {0b11110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b11110},
	'E': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b11111},
	'F': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b10000},
	'G': {0b01110, 0b10001, 0b10000, 0b10111, 0b10001, 0b10001, 0b01110},
	'#': {0b01010, 0b01010, 0b11111, 0b01010, 0b11111, 0b01010, 0b01010},
}

// nameAt is the picture's place in note p's disc, x and y from 0 to 1 across
// and down it.
func nameAt(p int, x, y float64) (u, v float32) {
	px := float64(p%namesWide*nameSide) + 1 + x*(nameSide-2)
	py := float64(tilesHigh*tile+p/namesWide*nameSide) + 1 + y*(nameSide-2)
	return float32(px / (tilesWide * tile)), float32(1 - py/(tilesHigh*tile+namesHigh))
}

// name paints note p's disc, lit by level.
func (t *Torus) name(p int, color [3]float64, level float64, put func(x, y int, c [3]float64)) {
	text := noteNames[p]
	left, top := (nameSide-(len(text)*6-1)*nameDot)/2, (nameSide-7*nameDot)/2
	for y := range nameSide {
		for x := range nameSide {
			r := math.Hypot(float64(x)+0.5-nameSide/2, float64(y)+0.5-nameSide/2) / (nameSide / 2)
			var c [3]float64
			for a := range c {
				c[a] = color[a]*(0.22+0.78*level) + 0.3*level*max(1-r, 0)
			}
			if lx, ly := (x-left)/nameDot, (y-top)/nameDot; t.Names && x >= left && y >= top && ly < 7 && lx/6 < len(text) && lx%6 < 5 {
				if letters[text[lx/6]][ly]&(1<<(4-lx%6)) != 0 {
					ink := 0.75 * (1 - level) // light on an unlit note, dark on a lit one
					c = [3]float64{ink, ink, ink}
				}
			}
			put(p%namesWide*nameSide+x, tilesHigh*tile+p/namesWide*nameSide+y, c)
		}
	}
}
