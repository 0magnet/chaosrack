package polychora

import (
	"math"
	"slices"
	"sync"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// sidesOf is how many sides each solid's faces have.
var sidesOf = [NumForms]int{Cells5: 3, Tesseract: 4, Cells16: 3, Cells24: 3, Cells120: 5, Cells600: 3}

// ringsOf are the flat rings of so many edges.
func ringsOf(of Polychoron, sides int) (out [][]int) {
	near := make([][]int, len(of.Corners))
	for _, e := range of.Edges {
		near[e[0]] = append(near[e[0]], e[1])
		near[e[1]] = append(near[e[1]], e[0])
	}
	var walk func(ring []int)
	walk = func(ring []int) {
		last := ring[len(ring)-1]
		if len(ring) == sides {
			// Each ring is met from both sides, and is kept from one.
			if ring[1] < last && slices.Contains(near[last], ring[0]) {
				out = append(out, slices.Clone(ring))
			}
			return
		}
		for _, next := range near[last] {
			if next > ring[0] && !slices.Contains(ring, next) && flat(of.Corners, append(ring, next)) {
				walk(append(ring, next))
			}
		}
	}
	for first := range of.Corners {
		walk([]int{first})
	}
	return out
}

// flat reports whether the last of ring is in the plane of its first three.
func flat(corners []Point, ring []int) bool {
	if len(ring) < 4 {
		return true
	}
	from := corners[ring[0]]
	less := func(n int, along ...Point) (d Point) {
		for k := range d {
			d[k] = corners[ring[n]][k] - from[k]
		}
		for _, a := range along {
			for k, much := 0, dot(d, a); k < len(d); k++ {
				d[k] -= much * a[k]
			}
		}
		return d
	}
	unit := func(p Point) Point {
		long := math.Sqrt(dot(p, p))
		for k := range p {
			p[k] /= long
		}
		return p
	}
	a := unit(less(1))
	off := less(len(ring)-1, a, unit(less(2, a)))
	return dot(off, off) < 1e-9
}

// Pane is how much of each face a skin covers, for what is behind to be seen
// between them.
const Pane = 0.72

// pane is one face of a skin: its corners in turn, and where each is in the
// picture.
type pane struct {
	corners []int
	places  [][2]float64
}

// panesMade are the panes of the solids, each made when it is first drawn.
var panesMade = func() (out [NumForms]func() []pane) {
	for i := range out {
		out[i] = sync.OnceValue(func() []pane { return panesOf(i) })
	}
	return out
}()

// panesMost is the most faces that each have the picture whole. On a solid with
// more they are too small for it, and are windows on one picture round it.
const panesMost = 96

// panesOf are the panes as they look upright and unmirrored from outside on the
// solid as it is before it is turned.
func panesOf(form int) (out []pane) {
	of, own := Of(form), panePlaces(sidesOf[form])
	rest := Shape{Form: form, View: 0.6}
	rings := ringsOf(of, sidesOf[form])
	for _, ring := range rings {
		at := make([][3]float64, len(ring))
		var middle [3]float64
		for i, n := range ring {
			at[i] = rest.Project(of.Corners[n])
			for k, x := range at[i] {
				middle[k] += x / float64(len(ring))
			}
		}
		if len(rings) > panesMost {
			out = append(out, pane{ring, roundPlaces(at, middle)})
			continue
		}
		var area, around [3]float64
		for i := range at {
			a, b := at[i], at[(i+1)%len(at)]
			for k := range area {
				area[k] += a[(k+1)%3]*b[(k+2)%3] - a[(k+2)%3]*b[(k+1)%3]
			}
		}
		facing := middle
		if dot3(middle, middle) < 1e-6 { // it goes through the middle
			facing = [3]float64{0.1, 0.2, 1}
		}
		if dot3(area, facing) < 0 {
			slices.Reverse(ring)
			slices.Reverse(at)
		}
		// Up is y, and away from the viewer on a face that lies flat.
		most, first := math.Inf(-1), 0
		for i := range at {
			for k := range around {
				around[k] = 0
				for j := range at {
					around[k] += (own[(j-i+len(at))%len(at)][1] - 0.5) * (at[j][k] - middle[k])
				}
			}
			if up := around[1] - 0.3*around[2]; up > most+1e-9 {
				most, first = up, i
			}
		}
		out = append(out, pane{slices.Concat(ring[first:], ring[:first]), own})
	}
	return out
}

func dot3(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// roundPlaces are where a face's corners are in a picture once round the solid.
func roundPlaces(at [][3]float64, middle [3]float64) [][2]float64 {
	turn := math.Atan2(middle[0], middle[2])
	out := make([][2]float64, len(at))
	for i, p := range at {
		// From the face's own middle, so that it is not torn where the picture ends.
		off := math.Remainder(math.Atan2(p[0], p[2])-turn, 2*math.Pi)
		high := p[1] / math.Max(math.Sqrt(dot3(p, p)), 1e-9)
		out[i] = [2]float64{0.5 + (turn+off)/(2*math.Pi), 0.5 + math.Asin(min(max(high, -1), 1))/math.Pi}
	}
	return out
}

// Skin is the solid's faces, each a pane of the picture.
func Skin(s Shape) geom.Skin {
	form := formOf(s.Form)
	of, sides := Of(form), sidesOf[form]
	var out geom.Skin
	for _, face := range panesMade[form]() {
		var middle Point
		var across, up float64
		for i, n := range face.corners {
			for k := range middle {
				middle[k] += of.Corners[n][k] / float64(sides)
			}
			across += face.places[i][0] / float64(sides)
			up += face.places[i][1] / float64(sides)
		}
		// A pane with the picture whole is a smaller picture; a window is less of it.
		seen := 1.0
		if len(panesMade[form]()) > panesMost {
			seen = Pane
		}
		var at [5]uint16
		for i, n := range face.corners {
			p := of.Corners[n]
			for k := range p {
				p[k] = middle[k] + Pane*(p[k]-middle[k])
			}
			at[i] = out.Add(s.Project(p), across+seen*(face.places[i][0]-across), up+seen*(face.places[i][1]-up))
		}
		for i := 2; i < sides; i++ {
			out.Triangles = append(out.Triangles, at[0], at[i-1], at[i])
		}
	}
	return out
}

// panePlaces are the corners of a face in the picture, against the clock: a
// square's are the picture's own, and another's as large as fit in it, standing
// on a side.
func panePlaces(sides int) [][2]float64 {
	out := make([][2]float64, sides)
	low, high := [2]float64{1, 1}, [2]float64{-1, -1}
	for i := range out {
		sin, cos := math.Sincos(2*math.Pi*(float64(i)+0.5)/float64(sides) - math.Pi/2)
		out[i] = [2]float64{cos, sin}
		for k, x := range out[i] {
			low[k], high[k] = min(low[k], x), max(high[k], x)
		}
	}
	for i := range out {
		for k := range out[i] {
			out[i][k] = (out[i][k] - low[k]) / (high[k] - low[k])
		}
	}
	return out
}
