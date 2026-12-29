package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// How far toward the viewer the model inside stands at each place of its picture, for
// the Rutt-Etra to be a relief of it. It is worked out from the model's own places, as
// the picture is on a graphics card and reading its depth back would hold up the frame.

// The size of the InsideDepth.
const (
	insideDepthWide = 160
	insideDepthHigh = 120
)

// InsideEye is how far off the page's eye is, in halves of the picture's height: that of
// an angle of view of 45 degrees.
var InsideEye = 1 / math.Tan(math.Pi/8)

// insideSpotsSide is at how many places across and up a solid fractal is asked where
// it is.
const insideSpotsSide = 96

// InsideDepth is the depth of a picture: the nearest thing at each place.
type InsideDepth struct {
	near  [insideDepthWide * insideDepthHigh]float32 // 0 is the middle, and insideNothing where nothing is
	sight InsideSight
	spots []insideSpot
}

// InsideSight is where the points of a model are in its picture, in halves of the
// picture's height from the middle.
type InsideSight struct {
	rows [3][3]float64
	off  [3]float64
	eye  float64 // 0 for one so far off that all lines of sight are alike
}

// insideAspect is the picture's shape.
const insideAspect = float64(InsideWide) / InsideHigh

// InsideSightOf is that of a picture framed by fit, seen at turn from eye.
func InsideSightOf(turn Turn, fit GridModelFit, eye float64) InsideSight {
	s := InsideSight{eye: eye}
	by := 1 / fit.Span(insideAspect)
	s.off = turn.Of([3]float64{-fit.Mid[0] * by, -fit.Mid[1] * by, -fit.Mid[2] * by})
	for along := range 3 {
		var unit [3]float64
		unit[along] = by
		for row, at := range turn.Of(unit) {
			s.rows[row][along] = at
		}
	}
	return s
}

// At is how far to the right and up p is seen, and how near it is.
func (s *InsideSight) At(p [3]float64) (x, y, near float64) {
	r := &s.rows
	x = r[0][0]*p[0] + r[0][1]*p[1] + r[0][2]*p[2] + s.off[0]
	y = r[1][0]*p[0] + r[1][1]*p[1] + r[1][2]*p[2] + s.off[1]
	near = r[2][0]*p[0] + r[2][1]*p[1] + r[2][2]*p[2] + s.off[2]
	if s.eye > 0 {
		larger := s.eye / max(s.eye-near, 0.1)
		x, y = x*larger, y*larger
	}
	return x, y, near
}

var insideNothing = float32(math.Inf(-1))

// Begin empties it for a picture seen as sight says.
func (d *InsideDepth) Begin(sight InsideSight) {
	for i := range d.near {
		d.near[i] = insideNothing
	}
	d.sight = sight
}

// insideSpot is a point of the model in the picture: its column and row, and how near.
type insideSpot struct{ x, y, near float64 }

func (d *InsideDepth) spot(p [3]float64) insideSpot {
	x, y, near := d.sight.At(p)
	return insideSpot{(x/insideAspect + 1) / 2 * insideDepthWide, (1 - y) / 2 * insideDepthHigh, near}
}

func (d *InsideDepth) put(x, y int, near float32) {
	if x < 0 || y < 0 || x >= insideDepthWide || y >= insideDepthHigh {
		return
	}
	if at := &d.near[y*insideDepthWide+x]; near > *at {
		*at = near
	}
}

// dot is a point, a cross of five places.
func (d *InsideDepth) dot(s insideSpot) {
	if !(s.x > -1 && s.y > -1 && s.x < insideDepthWide+1 && s.y < insideDepthHigh+1) {
		return
	}
	x, y, near := int(s.x), int(s.y), float32(s.near)
	d.put(x, y, near)
	d.put(x-1, y, near)
	d.put(x+1, y, near)
	d.put(x, y-1, near)
	d.put(x, y+1, near)
}

// patch is a piece of a surface, three places wide and high.
func (d *InsideDepth) patch(s insideSpot) {
	for dy := -1; dy <= 1; dy++ {
		d.dot(insideSpot{s.x, s.y + float64(dy), s.near})
	}
}

// line goes from a up to b, three places thick across the way it goes.
func (d *InsideDepth) line(a, b insideSpot) {
	dx, dy := b.x-a.x, b.y-a.y
	long := max(math.Abs(dx), math.Abs(dy))
	if !(long < 4*insideDepthWide) {
		return
	}
	n := int(long) + 1
	by := 1 / float64(n)
	dx, dy = dx*by, dy*by
	near, dnear := float32(a.near), float32((b.near-a.near)*by)
	acrossX, acrossY := 1, 0
	if math.Abs(dx) > math.Abs(dy) {
		acrossX, acrossY = 0, 1
	}
	px, py := a.x, a.y
	for range n {
		if px > -1 && py > -1 && px < insideDepthWide+1 && py < insideDepthHigh+1 {
			x, y := int(px), int(py)
			d.put(x, y, near)
			d.put(x-acrossX, y-acrossY, near)
			d.put(x+acrossX, y+acrossY, near)
		}
		px, py, near = px+dx, py+dy, near+dnear
	}
}

func (d *InsideDepth) face(a, b, c insideSpot) {
	area := (b.x-a.x)*(c.y-a.y) - (c.x-a.x)*(b.y-a.y)
	if !(math.Abs(area) > 1e-9 && math.Abs(area) < 1e9) {
		return
	}
	left, right := max(int(min(a.x, b.x, c.x)), 0), min(int(max(a.x, b.x, c.x)), insideDepthWide-1)
	top, foot := max(int(min(a.y, b.y, c.y)), 0), min(int(max(a.y, b.y, c.y)), insideDepthHigh-1)
	by := 1 / area
	vx, wx := (c.y-a.y)*by, -(b.y-a.y)*by
	nearV, nearW := b.near-a.near, c.near-a.near
	px := float64(left) + 0.5 - a.x
	for y := top; y <= foot; y++ {
		py := float64(y) + 0.5 - a.y
		v, w := px*vx-(c.x-a.x)*py*by, (b.x-a.x)*py*by+px*wx
		row := d.near[y*insideDepthWide : (y+1)*insideDepthWide]
		for x := left; x <= right; x++ {
			if v >= 0 && w >= 0 && v+w <= 1 {
				row[x] = max(row[x], float32(a.near+nearV*v+nearW*w))
			}
			v, w = v+vx, w+wx
		}
	}
}

// insideDotsApart is how close dots leave no gap between them.
const insideDotsApart = 1.5

// insideTrailMost is about how many points of a trail are taken: the places are few, and
// its points far more.
const insideTrailMost = 6000

// InsideTrailStep is by how many points a trail of n is gone along for the relief.
func InsideTrailStep(n int) int { return n/insideTrailMost + 1 }

// Figure takes a figure's lines or points, and its surface if it has one.
func (d *InsideDepth) Figure(f Figure) {
	if f.Surface != nil {
		d.Surface(f.Surface)
	}
	spots := d.spotsOf(len(f.Points))
	for i, p := range f.Points {
		spots[i] = d.spot(p)
	}
	switch f.Kind {
	case FigurePoints:
		for _, s := range spots {
			d.dot(s)
		}
	case FigurePath:
		for i := 1; i < len(spots); i++ {
			if len(f.Lights) == len(spots) && f.Lights[i-1] == 0 && f.Lights[i] == 0 {
				continue
			}
			d.line(spots[i-1], spots[i])
		}
	default:
		for i := 1; i < len(f.Edges); i += 2 {
			d.line(spots[f.Edges[i-1]], spots[f.Edges[i]])
		}
	}
}

func (d *InsideDepth) spotsOf(n int) []insideSpot {
	d.spots = slices.Grow(d.spots[:0], n)[:n]
	return d.spots
}

// Surface takes a surface's faces. One that may be seen through is a drawing on a sheet,
// and what it shows stands nowhere else.
func (d *InsideDepth) Surface(s *rasterview.Surface) { d.mesh(s.Verts, s.Faces) }

func (d *InsideDepth) mesh(verts []float32, faces []uint16) {
	spots := d.spotsOf(len(verts) / 5)
	for i := range spots {
		spots[i] = d.spot([3]float64{float64(verts[5*i]), float64(verts[5*i+1]), float64(verts[5*i+2])})
	}
	for i := 2; i < len(faces); i += 3 {
		d.face(spots[faces[i-2]], spots[faces[i-1]], spots[faces[i]])
	}
}

// spotted is a figure that knows the place seen at x, y of its sheet, -1 to 1 each way.
type spotted interface {
	SpotSeen(x, y float64) (at beampath.Point, seen bool)
}

// Model takes what of model run is not in its figure: the faces of a solid that is drawn
// as lines, and the places of one that is a picture on a sheet. It reports whether the
// figure's surface is only that sheet.
func (d *InsideDepth) Model(run *GridModel) (sheet bool) {
	if run == nil {
		return false
	}
	if verts, faces, solid := SkinMesh(run.Model, InsideKnob(run.Model), run.roll); solid {
		d.mesh(verts, faces)
	}
	s, ok := run.Sound.(spotted)
	if !ok {
		return false
	}
	const n = insideSpotsSide
	var row [2][n]insideSpot
	var seen [2][n]bool
	apart := 0.0 // two places seen side by side, in the depth's own
	for j := range n {
		for i := range n {
			at, found := s.SpotSeen((float64(i)+0.5)/n*2-1, (float64(j)+0.5)/n*2-1)
			seen[1][i] = found
			if !found {
				continue
			}
			row[1][i] = d.spot(at)
			if apart == 0 && i > 0 && seen[1][i-1] {
				apart = math.Hypot(row[1][i].x-row[1][i-1].x, row[1][i].y-row[1][i-1].y)
			}
			if apart < insideDotsApart {
				d.patch(row[1][i])
			}
		}
		for i := 1; j > 0 && i < n && apart >= insideDotsApart; i++ {
			a, b, c, e := seen[0][i-1], seen[0][i], seen[1][i-1], seen[1][i]
			if a && b && c {
				d.face(row[0][i-1], row[0][i], row[1][i-1])
			}
			if b && c && e {
				d.face(row[0][i], row[1][i], row[1][i-1])
			}
		}
		row[0], seen[0] = row[1], seen[1]
	}
	return true
}

// At is how far toward the viewer the model is at u, v of the picture, 0 to 1 across and
// down from the top left, in halves of the picture's height. Where nothing is it is 0,
// the middle of the model. Between places it is eased, but not over an edge.
func (d *InsideDepth) At(u, v float32) float32 {
	x, y := min(max(u*insideDepthWide-0.5, 0), insideDepthWide-1.001), min(max(v*insideDepthHigh-0.5, 0), insideDepthHigh-1.001)
	col, row := int(x), int(y)
	x, y = x-float32(col), y-float32(row)
	at := row*insideDepthWide + col
	a, b, c, e := d.near[at], d.near[at+1], d.near[at+insideDepthWide], d.near[at+insideDepthWide+1]
	if max(a, b, c, e)-min(a, b, c, e) < insideEdge {
		return (a*(1-x)+b*x)*(1-y) + (c*(1-x)+e*x)*y
	}
	if x >= 0.5 {
		a, c = b, e
	}
	if y >= 0.5 {
		a = c
	}
	if a == insideNothing {
		return 0
	}
	return a
}

// insideEdge is how much farther one place is than the next where one thing ends before
// another, in halves of the picture's height.
const insideEdge = 0.1

// RuttDeep reports whether the lines are to be lifted by the depth of the model inside.
func RuttDeep(knob func(id string) float64) bool {
	return knobInt(knob(RuttHeight)) == 2 && !RuttListens(knob)
}

// RuttRelief lifts the lines by d, bent as the magnet bends the picture. At DISP 2 the
// relief is as deep as the model is.
func RuttRelief(knob func(id string) float64, d *InsideDepth, bend *videochain.BendPlaces) func(videoin.RuttEtraPoint) (height, place float32) {
	contrast := float32(knob(RuttContrast))
	if contrast <= 0 {
		contrast = 1
	}
	return func(p videoin.RuttEtraPoint) (height, place float32) {
		u, v := bend.From(p.U, p.V)
		if u < 0 || u > 1 || v < 0 || v > 1 {
			return 0.5, 0
		}
		return min(max(0.5+0.5*contrast*d.At(u, v), 0), 1), 0
	}
}
