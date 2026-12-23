package harmony

import (
	"cmp"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The Harmony Torus and the Song Sphere as one beam draws them, on an XY scope.

// The torus's net is eight loops: the three rings of minor thirds, the four
// loops of major thirds round the tube, and the fifths, which come back only
// after all twelve notes. The beam goes round each in turn.

const (
	netParts = 14 // the pieces of the way from a note to the next
	netRest  = 0.85
	netUnder = 0.4 // while notes sound
)

// Beam puts the torus now in path.
func (t *Torus) Beam(path *beampath.Path) {
	path.Reset()
	level := &t.Listener.Level
	dim := netRest + (netUnder-netRest)*slices.Max(level[:])
	loop := func(from, interval int) {
		p, at := from, placeOf(from)
		iv := intervals[interval]
		for first := true; first || p != from; first = false {
			q := (p + iv.up) % Classes
			t.stretch(path, at, iv.step, p, q, dim, level[p], level[q], 0, first)
			at = [2]float64{at[0] + iv.step[0], at[1] + iv.step[1]}
			p = q
		}
	}
	for v := range tubeSteps {
		loop(v*4%Classes, 0)
	}
	for u := range ringSteps {
		loop(u*3%Classes, 1)
	}
	loop(0, 2)
	t.chordsBeam(path)
	t.wayBeam(path)
	var labels []beampath.Label
	for p := range Classes {
		at := t.at(placeOf(p), 0.004)
		path.Rest(at, Size*(0.013+0.014*level[p]), hueOf(p), 1.5+1.1*level[p])
		labels = append(labels, beampath.Label{
			Text: NoteName(p), At: at, Room: Size * 0.03, High: Size * 0.1, Hue: hueOf(p), Light: 1.35 + level[p], Must: true, Outward: true,
		})
	}
	if t.Names {
		// The ones sounding choose first.
		slices.SortStableFunc(labels, func(a, b beampath.Label) int { return cmp.Compare(b.Light, a.Light) })
		t.names.Write(path, t.View, labels, Size)
	}
}

// hueOf is note p's place along the colors: the hue round the octave.
func hueOf(p int) float64 { return float64(p) / Classes }

// stretch draws from note p at a place to note q a step on, lit by dim and by
// how much each sounds: from a note sounding the light goes out along every
// way from it, and between two it fills the way.
func (t *Torus) stretch(path *beampath.Path, at, step [2]float64, p, q int, dim, a, b, lift float64, begin bool) {
	from, to := hueOf(p), hueOf(q)
	to = from + math.Remainder(to-from, 1) // the short way round the hues
	both := math.Sqrt(a * b)
	round := math.Floor(from)
	for i := range netParts + 1 {
		f := float64(i) / netParts
		light := dim + max(1.5*both, 1.2*a*(1-f)*(1-f), 1.2*b*f*f)
		spot := t.at([2]float64{at[0] + step[0]*f, at[1] + step[1]*f}, lift)
		raw := from + (to-from)*f
		hue := raw - math.Floor(raw)
		switch {
		case i == 0 && begin:
			path.Begin(spot, hue, light)
		case i > 0 && math.Floor(raw) != round:
			// Past the end of the octave: out at one end of the hues and in at
			// the other, in one place.
			edge := max(round, math.Floor(raw)) - round
			path.To(spot, edge, light)
			path.To(spot, 1-edge, light)
			path.To(spot, hue, light)
		default: // at the start too, where the last stretch ended
			path.To(spot, hue, light)
		}
		round = math.Floor(raw)
	}
}

// chordsBeam traces the triangle of each chord sounding, and twice more inside
// it, so that it stands out from two notes that only touch.
func (t *Torus) chordsBeam(path *beampath.Path) {
	level := &t.Listener.Level
	for p := range Classes {
		for _, third := range [2]int{1, 0} {
			q, r := (p+intervals[third].up)%Classes, (p+7)%Classes
			lit := chordLit(level[p], level[q], level[r])
			if lit == 0 {
				continue
			}
			at, mid := placeOf(p), intervals[third].step
			corners := [3][2]float64{at, {at[0] + mid[0], at[1] + mid[1]}, {at[0] - 1, at[1] + 1}}
			middle := [2]float64{(corners[0][0] + corners[1][0] + corners[2][0]) / 3, (corners[0][1] + corners[1][1] + corners[2][1]) / 3}
			notes := [3]int{p, q, r}
			for _, size := range [3]float64{1, 0.72, 0.44} {
				within := func(c [2]float64) [2]float64 {
					return [2]float64{middle[0] + (c[0]-middle[0])*size, middle[1] + (c[1]-middle[1])*size}
				}
				for i := range 3 {
					j := (i + 1) % 3
					a, b := within(corners[i]), within(corners[j])
					t.stretch(path, a, [2]float64{b[0] - a[0], b[1] - a[1]}, notes[i], notes[j], lit*(1+0.9*size), 0, 0, 0.006, i == 0)
				}
			}
		}
	}
}

// wayBeam is the way from chord to chord, the newest stretch the brightest.
func (t *Torus) wayBeam(path *beampath.Path) {
	most := int(min(max(t.Path, 0), stopsMax-1) + 0.5)
	n := len(t.stops)
	if n < 2 || most == 0 || t.fading <= 0 {
		return
	}
	for k := range min(most, n-1) {
		a, b := t.stops[n-2-k], t.stops[n-1-k]
		if k == 0 {
			b = [2]float64{a[0] + (b[0]-a[0])*t.grown, a[1] + (b[1]-a[1])*t.grown}
		}
		for i := range netParts + 1 {
			f := float64(i) / netParts
			back := float64(k) + t.grown - f
			light := 1.5 * min(max(1-back/float64(most), 0), 1) * t.fading
			spot := t.at([2]float64{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}, 0.05)
			if i == 0 {
				path.Begin(spot, wayHue, light)
			} else {
				path.To(spot, wayHue, light)
			}
		}
		path.Rest(t.at(b, 0.05), Size*0.01, wayHue, t.fading*1.6)
	}
}

// wayHue is the path's place along the colors, a yellow in the notes' hues.
const wayHue = 1.0 / 6

// Beam puts the sphere now in path: the ribbons the sound has drawn, the oldest
// first, and nothing where there are none. A ribbon is as wide as three lines
// of the beam side by side.
func (s *Sphere) Beam(path *beampath.Path) {
	path.Reset()
	s.orbitsBeam(path)
	for i := range s.layers {
		l := &s.layers[i]
		left := min(max(l.light, 0), 1)
		s.windBeam(path, l, memory*left*left)
	}
	s.windBeam(path, &s.live, 1.7*s.live.light)
}

const (
	orbitParts = 90
	orbitRest  = 0.5 // an orbit's light in silence
	orbitUnder = 0.14
)

// orbitsBeam draws the way round that each note of middle C's octave takes when
// it sounds alone, faintly and in the note's color: where the ribbons will be.
func (s *Sphere) orbitsBeam(path *beampath.Path) {
	busy := s.live.light
	for i := range s.layers {
		busy = max(busy, s.layers[i].light)
	}
	light := orbitRest + (orbitUnder-orbitRest)*min(max(busy, 0), 1)
	v := s.View
	if v.Across == (beampath.Point{}) {
		v = beampath.ViewFront
	}
	for i := range orbitParts + 1 { // the sphere's own outline
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / orbitParts)
		if to := v.Moved(beampath.Point{}, Size*cos, Size*sin); i == 0 {
			path.Begin(to, 0.5, 1.2*light)
		} else {
			path.To(to, 0.5, 1.2*light)
		}
	}
	tiltSin, tiltCos := math.Sincos(orbitTilt)
	lag := min(max(s.Lag, 10), 170) * math.Pi / 180
	for note := range Classes {
		sin, cos := math.Sincos((s.longitudeOf(note) - s.turn*min(max(s.Follow, 0), 1)) * math.Pi / 180)
		for i := range orbitParts + 1 {
			// As trace has a lone note, at the lag set.
			turn := 2 * math.Pi * float64(i) / orbitParts
			a, b, c := math.Cos(turn+lag), math.Cos(turn), math.Cos(turn-lag)
			x, y, z := (a-c)/math.Sqrt2, (a+c)/math.Sqrt2, b
			y, z = y*tiltCos+z*tiltSin, z*tiltCos-y*tiltSin
			k := Size / math.Max(math.Sqrt(x*x+y*y+z*z), 1e-6)
			to := [3]float64{k * (x*cos + z*sin), k * y, k * (z*cos - x*sin)}
			if i == 0 {
				path.Begin(to, hueOf(note), light)
			} else {
				path.To(to, hueOf(note), light)
			}
		}
	}
}

// ribbonsFine is how many points the ribbons before may have for the next to be
// drawn fine: all of them fit in the 65536 that a line is drawn from.
const ribbonsFine = 24000

// ribbonHurry is the longest stretch, in radians, that is drawn in one piece.
const ribbonHurry = 0.06

func (s *Sphere) windBeam(path *beampath.Path, r *ribbon, light float64) {
	if light < 0.01 {
		return
	}
	sin, cos := math.Sincos((s.longitudeOf(r.lowest) - s.turn*min(max(s.Follow, 0), 1)) * math.Pi / 180)
	at := func(i int) [3]float64 {
		p := &r.at[(i+ribbonParts)%ribbonParts]
		return [3]float64{p[0]*cos + p[2]*sin, p[1], p[2]*cos - p[0]*sin}
	}
	// Coarser, only when there would be more points than a line is drawn from.
	every := 2
	if light > 0.8 || path.Len() < ribbonsFine {
		every = 1
	}
	half := s.Wide * math.Pi / 360
	hue := hueOf(r.lowest)
	for strand := -1; strand <= 1; strand++ {
		across, dim := float64(strand)*half, 1.0
		if strand != 0 {
			if half < 0.004 {
				continue
			}
			dim = 0.5
		}
		begun := false
		put := func(p, a, b [3]float64, bright float64) {
			dir := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
			side := [3]float64{p[1]*dir[2] - p[2]*dir[1], p[2]*dir[0] - p[0]*dir[2], p[0]*dir[1] - p[1]*dir[0]}
			if long := math.Sqrt(side[0]*side[0] + side[1]*side[1] + side[2]*side[2]); long > 1e-9 {
				for k := range side {
					p[k] += side[k] * across / long
				}
			}
			for k := range p {
				p[k] *= Size
			}
			lit := light * dim * (0.15 + 0.85*bright)
			if !begun {
				path.Begin(p, hue, lit)
				begun = true
				return
			}
			path.To(p, hue, lit)
		}
		for i := 0; i < ribbonParts; i += every {
			p, next := at(i), at(i+every)
			put(p, at(i-every), next, r.bright[i])
			// Round the sphere and not through it, where the ribbon hurries.
			way := arc(p, next)
			parts := min(int(way/ribbonHurry), 24)
			if parts < 1 || way > 3.1 {
				continue
			}
			for k := 1; k <= parts; k++ {
				u := float64(k) / float64(parts+1)
				wa, wb := math.Sin((1-u)*way)/math.Sin(way), math.Sin(u*way)/math.Sin(way)
				var q [3]float64
				for x := range q {
					q[x] = wa*p[x] + wb*next[x]
				}
				put(q, p, next, r.bright[i]+(r.bright[(i+every)%ribbonParts]-r.bright[i])*u)
			}
		}
		put(at(0), at(-every), at(every), r.bright[0])
	}
}
