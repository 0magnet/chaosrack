package harmony

import (
	"math"
	"slices"
)

// ribbon is a sound's way round the sphere.
type ribbon struct {
	at     [][3]float64 // directions, none far from the one before
	bright []float64    // less where it only hurries across
	beside [][3]float64 // to one side of it, less than 1 long where it is jagged
	chord  [Classes]bool
	lowest int // the lowest note, or noNote
	octave int // of it, from middle C's
	light  float64
	ideal  bool // of a key's pure tone, with no sound heard yet
}

// noNote is the lowest note of a sound that has none.
const noNote = -1

const (
	ribbonFine  = 480  // the fewest points of the sound on a ribbon
	ribbonMost  = 1400 // and the most
	ribbonAll   = 2400 // with what is put between them
	ribbonHurry = 0.06 // the longest stretch, in radians, drawn in one piece
)

func (r *ribbon) copied() ribbon {
	c := *r
	c.at, c.bright, c.beside = slices.Clone(r.at), slices.Clone(r.bright), slices.Clone(r.beside)
	return c
}

// keep has r be what from is now, in the room it has.
func (r *ribbon) keep(from *ribbon) {
	r.at, r.bright = append(r.at[:0], from.at...), append(r.bright[:0], from.bright...)
	r.beside = append(r.beside[:0], from.beside...)
	r.chord, r.lowest, r.octave, r.light, r.ideal = from.chord, from.lowest, from.octave, from.light, from.ideal
}

// wound has r be the directions of signal over long samples from from: the
// sound, what it is lag later and lag earlier, as the Polar Embedding with
// the length left out. rms is how loud it is, and tilt how far an orbit is
// tipped, in radians.
func (r *ribbon) wound(signal func(i float64) float64, from, long, lag, rms, tilt float64) {
	n := int(min(max(long, ribbonFine), ribbonMost))
	sin, cos := math.Sincos(tilt)
	at, bright := r.at[:0], r.bright[:0]
	way, last := 0.0, [3]float64{0, 0, 1}
	var ways [ribbonMost + 1]float64
	for i := range n + 1 {
		t := from + long*float64(i)/float64(n)
		a, b, c := signal(t+lag), signal(t), signal(t-lag)
		// A lone note is a ring round the planet, tipped as an orbit is.
		x, y, z := (a-c)/math.Sqrt2, (a+c)/math.Sqrt2, b
		y, z = y*cos+z*sin, z*cos-y*sin
		length := math.Sqrt(x*x + y*y + z*z)
		if length > 1e-3*rms {
			last = [3]float64{x / length, y / length, z / length}
		}
		at, bright = append(at, last), append(bright, min(length/(0.57*rms+1e-12), 1))
		if i > 0 {
			ways[i] = arc(at[i-1], at[i])
			way += ways[i]
		}
	}
	// Round the sphere and not through it, where the sound hurries: more
	// points, put in from the end so that they need no other room.
	hurry := max(ribbonHurry, way/float64(ribbonAll-ribbonMost))
	more := 0
	for i := 1; i <= n; i++ {
		more += int(ways[i] / hurry)
	}
	put := len(at) + more
	at, bright = slices.Grow(at, more)[:put], slices.Grow(bright, more)[:put]
	for i := n; i > 0; i-- {
		p, q, b0, b1 := at[i-1], at[i], bright[i-1], bright[i]
		put--
		at[put], bright[put] = q, b1
		parts := int(ways[i] / hurry)
		for k := parts; k > 0; k-- {
			u := float64(k) / float64(parts+1)
			put--
			at[put], bright[put] = between(p, q, ways[i], u), b0+(b1-b0)*u
		}
	}
	r.at, r.bright = at, bright
	r.sided()
}

// sided finds which way is beside the ribbon at each point, from a stretch of it
// on both sides. Where that is jagged there is no beside, and the lines along the
// edges run into the middle one.
func (r *ribbon) sided() {
	const stretch = 5
	n := len(r.at)
	r.beside = slices.Grow(r.beside[:0], n)[:n]
	way := make([]float64, n)
	for i := 1; i < n; i++ {
		way[i] = way[i-1] + apart(r.at[i-1], r.at[i])
	}
	for i, p := range r.at {
		a, b := max(i-stretch, 0), min(i+stretch, n-1)
		dir := [3]float64{r.at[b][0] - r.at[a][0], r.at[b][1] - r.at[a][1], r.at[b][2] - r.at[a][2]}
		long := math.Max(way[b]-way[a], 1e-9)
		r.beside[i] = [3]float64{
			(p[1]*dir[2] - p[2]*dir[1]) / long, (p[2]*dir[0] - p[0]*dir[2]) / long, (p[0]*dir[1] - p[1]*dir[0]) / long,
		}
	}
}

// apart is how far a is from b.
func apart(a, b [3]float64) float64 {
	x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return math.Sqrt(x*x + y*y + z*z)
}

// between is the direction u of the way from p to q, which are far apart.
func between(p, q [3]float64, far, u float64) (out [3]float64) {
	if far > 3.1 { // opposite: there is no one way
		if u < 0.5 {
			return p
		}
		return q
	}
	a, b := math.Sin((1-u)*far)/math.Sin(far), math.Sin(u*far)/math.Sin(far)
	for k := range out {
		out[k] = a*p[k] + b*q[k]
	}
	return out
}

// arc is the angle from direction a to b.
func arc(a, b [3]float64) float64 {
	return math.Acos(min(max(a[0]*b[0]+a[1]*b[1]+a[2]*b[2], -1), 1))
}
