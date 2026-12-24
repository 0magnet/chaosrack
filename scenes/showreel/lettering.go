package main

import "math"

// glyphs are the letters as one stroke each, from the bottom left of a cell
// 1 wide and 1.7 high to its bottom right, so the beam never has to jump.
var glyphs = map[rune][][2]float64{
	'C': {{0, 0}, {0, 1}, {1, 1}, {0, 1}, {0, 0}, {1, 0}},
	'H': {{0, 0}, {0, 1}, {0, .5}, {1, .5}, {1, 1}, {1, 0}},
	'A': {{0, 0}, {0, 1}, {1, 1}, {1, .5}, {0, .5}, {1, .5}, {1, 0}},
	'O': {{0, 0}, {0, 1}, {1, 1}, {1, 0}, {0, 0}, {1, 0}},
	'S': {{0, 0}, {1, 0}, {1, .5}, {0, .5}, {0, 1}, {1, 1}, {0, 1}, {0, .5}, {1, .5}, {1, 0}},
	'R': {{0, 0}, {0, 1}, {1, 1}, {1, .5}, {0, .5}, {.4, .5}, {1, 0}},
	'K': {{0, 0}, {0, 1}, {0, .5}, {1, 1}, {0, .5}, {1, 0}},
}

const (
	glyphHeight = 1.7
	glyphGap    = 0.55
	// lineGap is from the foot of one line to the head of the next.
	lineGap    = 0.85
	pathPoints = 2048
	// harmonicMost is how many overtones either way the letters are built of.
	harmonicMost = 160
	// pathHurry is how much faster the beam goes between the letters and
	// along the lines under them, which keeps those thin.
	pathHurry = 4.0
)

// lettering is words as one closed line, which a beam goes round once in a
// period of its sound, and the overtones of that sound.
type lettering struct {
	harmonics [2*harmonicMost + 1]complex128 // from -harmonicMost up
	// shapes are the words made of the first harmonics alone, by how many.
	shapes map[int]*[pathPoints]complex128
}

// letteringOf is lines under each other, each as wide as the first.
func letteringOf(lines ...string) *lettering {
	path := letterPath(lines)
	w := &lettering{shapes: map[int]*[pathPoints]complex128{}}
	for h := range w.harmonics {
		s, co := math.Sincos(-2 * math.Pi * float64(h-harmonicMost) / pathPoints)
		turn, r := complex(co, s), complex(1, 0)
		for _, p := range path {
			w.harmonics[h] += p * r
			r *= turn
		}
		w.harmonics[h] /= pathPoints
	}
	return w
}

// letterPath is lines as one closed line of pathPoints points, the way back from
// each drawn as a line under it, from -1 to 1 across.
func letterPath(lines []string) (path [pathPoints]complex128) {
	type leg struct {
		from, to complex128
		cost     float64
	}
	var legs []leg
	var at complex128
	started := false
	to := func(p complex128, hurry float64) {
		if d := math.Hypot(real(p-at), imag(p-at)); started && d > 0 {
			legs = append(legs, leg{at, p, d / hurry})
		}
		at, started = p, true
	}
	across := func(line string) float64 { return float64(len(line))*(1+glyphGap) - glyphGap }
	width := across(lines[0])
	under := glyphGap
	if len(lines) > 1 {
		under = lineGap / 2
	}
	top := float64(len(lines)-1) * (glyphHeight + lineGap)
	for i, line := range lines {
		foot, stretch := top-float64(i)*(glyphHeight+lineGap), width/across(line)
		x := 0.0
		for _, r := range line {
			for i, p := range glyphs[r] {
				hurry := 1.0
				if i == 0 {
					hurry = pathHurry
				}
				to(complex((x+p[0])*stretch, foot+p[1]*glyphHeight), hurry)
			}
			x += 1 + glyphGap
		}
		to(complex(width, foot-under), pathHurry)
		if i == len(lines)-1 && i > 0 {
			break
		}
		to(complex(0, foot-under), pathHurry)
	}
	if len(lines) > 1 {
		// Back up beside the letters.
		to(complex(-glyphGap, -under), pathHurry)
		to(complex(-glyphGap, top-under), pathHurry)
	}
	to(complex(0, top), pathHurry)
	total := 0.0
	for _, l := range legs {
		total += l.cost
	}
	middle := complex(width/2, (top+glyphHeight)/2)
	i, before := 0, 0.0
	for k := range path {
		s := total * float64(k) / pathPoints
		for i < len(legs)-1 && s > before+legs[i].cost {
			before += legs[i].cost
			i++
		}
		l := legs[i]
		p := l.from + complex((s-before)/l.cost, 0)*(l.to-l.from)
		path[k] = (p - middle) * complex(2/width, 0)
	}
	return path
}

// shape is the words made of n harmonics, the last ones softened so that the
// lines do not ripple.
func (w *lettering) shape(n int) *[pathPoints]complex128 {
	n = min(max(n, 1), harmonicMost)
	if s := w.shapes[n]; s != nil {
		return s
	}
	out := &[pathPoints]complex128{}
	for h, c := range w.harmonics {
		k := h - harmonicMost
		if k == 0 || k > n || k < -n {
			continue
		}
		c *= complex(1-0.5*math.Pow(math.Abs(float64(k))/float64(n), 3), 0)
		s, co := math.Sincos(2 * math.Pi * float64(k) / pathPoints)
		turn, r := complex(co, s), complex(1, 0)
		for i := range out {
			out[i] += c * r
			r *= turn
		}
	}
	w.shapes[n] = out
	return out
}

// point is where the beam is at round, 0 to 1 of the way, in the words made of
// the first most harmonics, a last one coming in with the share over a whole
// number.
func (w *lettering) point(round, most float64) complex128 {
	at := round * pathPoints
	k := int(at)
	f := complex(at-float64(k), 0)
	look := func(n int) complex128 {
		s := w.shape(n)
		return s[k%pathPoints]*(1-f) + s[(k+1)%pathPoints]*f
	}
	p := look(int(most))
	if g := most - math.Floor(most); g > 0 && int(most) < harmonicMost {
		p += (look(int(most)+1) - p) * complex(g, 0)
	}
	return p
}
