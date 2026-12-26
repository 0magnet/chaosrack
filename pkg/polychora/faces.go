package polychora

import (
	"cmp"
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

// panesOf are the panes as they look upright and unmirrored from outside on the
// solid as it is before it is turned.
func panesOf(form int) (out []pane) {
	of, own := Of(form), panePlaces(sidesOf[form])
	rest := Shape{Form: form, View: 0.6}
	for _, ring := range ringsOf(of, sidesOf[form]) {
		at := make([][3]float64, len(ring))
		var middle [3]float64
		for i, n := range ring {
			at[i] = rest.Project(of.Corners[n])
			for k, x := range at[i] {
				middle[k] += x / float64(len(ring))
			}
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

// face is a solid's face: its corners in turn, and the two cells it is between,
// as the directions they face.
type face struct {
	corners []int
	cells   [2]Point
}

// facesMade are the faces of the solids, each solid's made when it is first drawn.
var facesMade = func() (out [NumForms]func() []face) {
	for i := range out {
		out[i] = sync.OnceValue(func() []face { return facesBetweenCells(i) })
	}
	return out
}()

func facesBetweenCells(form int) (out []face) {
	of, cells := Of(form), cellsOf(form)
	for _, ring := range ringsOf(of, sidesOf[form]) {
		var middle Point
		for _, n := range ring {
			for k := range middle {
				middle[k] += of.Corners[n][k]
			}
		}
		near := slices.Clone(cells)
		slices.SortFunc(near, func(a, b Point) int { return cmp.Compare(dot(b, middle), dot(a, middle)) })
		out = append(out, face{ring, [2]Point{near[0], near[1]}})
	}
	return out
}

// cellsOf are the directions that the cells of a solid face: the corners of the
// solid that is its dual.
func cellsOf(form int) (out []Point) {
	switch form {
	case Tesseract:
		return axisCorners()
	case Cells16:
		return tesseractCorners()
	case Cells24: // another 24-cell, between the axes
		for i := range 4 {
			for j := range i {
				for signs := range 4 {
					var p Point
					p[i], p[j] = math.Sqrt2/2*float64(1-signs&1*2), math.Sqrt2/2*float64(1-signs&2)
					out = append(out, p)
				}
			}
		}
		return out
	case Cells120:
		return cells600Corners()
	case Cells600:
		return cells120Corners()
	}
	for _, p := range simplexCorners() {
		for k := range p {
			p[k] = -p[k]
		}
		out = append(out, p)
	}
	return out
}

// facing is how a solid's cells stand to the eye in the fourth dimension: a cell
// is seen from outside or, being on the far side, from within.
func (s Shape) facing() func(cell Point) bool {
	form := formOf(s.Form)
	corner, off := Of(form).Corners[0], -1.0
	for _, cell := range cellsOf(form) {
		off = max(off, dot(cell, corner))
	}
	// The eye is 1/View off on the fourth axis, turned back to where the solid
	// is not turned yet.
	eye := Point{0, 0, 0, 1}
	for k := len(s.Turn) - 1; k >= 0; k-- {
		sin, cos := math.Sincos(-s.Turn[k] * math.Pi / 180)
		eye[k], eye[3] = eye[k]*cos-eye[3]*sin, eye[k]*sin+eye[3]*cos
	}
	off *= min(max(s.View, 0), ViewMax)
	return func(cell Point) bool { return dot(cell, eye) > off+1e-9 }
}

// Skin is the solid with a picture on it.
//
// Turned into three dimensions, a solid lies in them twice over: the cells on its
// near side fill the shape and so do those on its far side, and the faces of one
// cut through the other's. So a solid of many cells has only its outermost faces,
// which are the ones between a near cell and a far one. They close up without a
// gap however it is turned. One of hundreds of faces has one picture round them
// all, and any other a picture on each.
func Skin(s Shape) geom.Skin {
	form := formOf(s.Form)
	var out geom.Skin
	near := s.facing()
	for i, f := range facesMade[form]() {
		switch {
		case form < Cells16:
			s.pane(&out, panesMade[form]()[i])
		case near(f.cells[0]) == near(f.cells[1]):
		case form < Cells120:
			s.pane(&out, panesMade[form]()[i])
		default:
			s.round(&out, f.corners)
		}
	}
	return out
}

// pane adds a pane to out, smaller than its face.
func (s Shape) pane(out *geom.Skin, p pane) {
	of := Of(s.Form)
	var middle Point
	for _, n := range p.corners {
		for k := range middle {
			middle[k] += of.Corners[n][k] / float64(len(p.corners))
		}
	}
	var at [5]uint16
	for i, n := range p.corners {
		c := of.Corners[n]
		for k := range c {
			c[k] = middle[k] + Pane*(c[k]-middle[k])
		}
		at[i] = out.Add(s.Project(c), p.places[i][0], p.places[i][1])
	}
	for i := 2; i < len(p.corners); i++ {
		out.Triangles = append(out.Triangles, at[0], at[i-1], at[i])
	}
}

// roundCuts is how many parts each side of a triangle of the outermost faces is
// cut in, for the picture to bend round the solid.
const roundCuts = 3

// round adds a face to out, with its part of a picture that is once round the
// solid. The picture stays where it is as the solid turns in the fourth dimension.
func (s Shape) round(out *geom.Skin, corners []int) {
	of := Of(s.Form)
	at := make([][3]float64, len(corners))
	var middle [3]float64
	for i, n := range corners {
		at[i] = s.Project(of.Corners[n])
		for k, x := range at[i] {
			middle[k] += x / float64(len(corners))
		}
	}
	if top := poleOn(at, middle); top != nil {
		middle = *top
	}
	for i := range at {
		a, b := at[i], at[(i+1)%len(at)]
		on := func(i, j int) (p [3]float64) {
			for k := range p {
				p[k] = middle[k] + (float64(i)*(a[k]-middle[k])+float64(j)*(b[k]-middle[k]))/roundCuts
			}
			return p
		}
		for i := range roundCuts {
			for j := range roundCuts - i {
				roundPiece(out, on(i, j), on(i+1, j), on(i, j+1))
				if i+j < roundCuts-1 {
					roundPiece(out, on(i+1, j), on(i+1, j+1), on(i, j+1))
				}
			}
		}
	}
}

// poleOn is where the upright axis goes through a face, nil when it does not.
func poleOn(at [][3]float64, middle [3]float64) *[3]float64 {
	for i := range at {
		a, b := at[i], at[(i+1)%len(at)]
		cross := func(p, q [3]float64) float64 { return p[0]*q[2] - p[2]*q[0] }
		all, ka, kb, km := cross(a, b)+cross(b, middle)+cross(middle, a), cross(b, middle), cross(middle, a), cross(a, b)
		if math.Abs(all) < 1e-12 {
			continue
		}
		if ka, kb, km = ka/all, kb/all, km/all; ka >= 0 && kb >= 0 && km >= 0 {
			return &[3]float64{0, ka*a[1] + kb*b[1] + km*middle[1], 0}
		}
	}
	return nil
}

// roundPiece adds a triangle to out, each corner where the picture has its
// direction from the middle of the solid.
func roundPiece(out *geom.Skin, corners ...[3]float64) {
	var x, z float64
	for _, p := range corners {
		x, z = x+p[0], z+p[2]
	}
	// From the triangle's own middle, so that it is not torn where the picture ends.
	turn := math.Atan2(x, z)
	for _, p := range corners {
		off, flat := 0.0, math.Hypot(p[0], p[2])
		if flat > 1e-9 {
			off = math.Remainder(math.Atan2(p[0], p[2])-turn, 2*math.Pi)
		}
		out.Triangles = append(out.Triangles, out.Add(p, 0.5+(turn+off)/(2*math.Pi), 0.5+math.Atan2(p[1], flat)/math.Pi))
	}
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
