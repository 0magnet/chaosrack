package harmony

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The Harmony Torus and the Song Sphere as one beam draws them, on an XY scope.

// The torus's net is eight loops: the three rings of minor thirds, the four
// loops of major thirds round the tube, and the fifths, which come back only
// after all twelve notes. The beam goes round each in turn.

const (
	netParts = 14 // the pieces of the way from a note to the next
	netDim   = 0.4
)

// Beam puts the torus now in path.
func (t *Torus) Beam(path *beampath.Path) {
	path.Reset()
	level := &t.Listener.Level
	loop := func(from, interval int) {
		p, at := from, placeOf(from)
		iv := intervals[interval]
		for first := true; first || p != from; first = false {
			q := (p + iv.up) % Classes
			t.stretch(path, at, iv.step, p, q, netDim, level[p], level[q], 0, first)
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
	for p := range Classes {
		at := t.at(placeOf(p), 0.004)
		path.Rest(at, Size*(0.009+0.016*level[p]), hueOf(p), 0.7+0.9*level[p])
		if t.Names {
			t.nameBeam(path, p, at, level[p])
		}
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
		light := dim + max(0.95*both, 0.8*a*(1-f)*(1-f), 0.8*b*f*f)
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
					t.stretch(path, a, [2]float64{b[0] - a[0], b[1] - a[1]}, notes[i], notes[j], lit*(0.7+0.7*size), 0, 0, 0.006, i == 0)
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
			light := 1.1 * min(max(1-back/float64(most), 0), 1) * t.fading
			spot := t.at([2]float64{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}, 0.05)
			if i == 0 {
				path.Begin(spot, wayHue, light)
			} else {
				path.To(spot, wayHue, light)
			}
		}
		path.Rest(t.at(b, 0.05), Size*0.008, wayHue, t.fading*0.9)
	}
}

// wayHue is the path's place along the colors, a yellow in the notes' hues.
const wayHue = 1.0 / 6

// nameBeam writes note p's name by its dot, to be read in the opening pose.
func (t *Torus) nameBeam(path *beampath.Path, p int, at [3]float64, level float64) {
	out := tipped(at)
	long := math.Max(math.Hypot(out[0], out[1]), 1e-6)
	out[0] += Size * 0.09 * out[0] / long
	out[1] += Size * 0.09 * out[1] / long
	path.Text(NoteName(p), untipped(out), [3]float64{1}, untipped([3]float64{0, 1}), Size*0.075, hueOf(p), 0.55+0.6*level)
}

// Beam puts the sphere now in path: the ribbons the sound has drawn, the oldest
// first, and nothing where there are none. A ribbon is as wide as three lines
// of the beam side by side.
func (s *Sphere) Beam(path *beampath.Path) {
	path.Reset()
	for i := range s.layers {
		l := &s.layers[i]
		left := min(max(l.light, 0), 1)
		s.windBeam(path, l, memory*left*left)
	}
	s.windBeam(path, &s.live, 1.15*s.live.light)
	if path.Len() == 0 { // nothing heard: the beam rests in the middle
		path.Rest([3]float64{}, Size*0.012, 0, 0.8)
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
