package attractor

import (
	"cmp"
	"image"
	"math"
	"slices"
	"sync"

	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/measure"
)

// What the Video Solids model has the Video bay's pictures on: the cube of videocube.go,
// another solid with flat faces, or nothing, each channel standing free beside the others.

// The positions of VideoCubeSolid. From VideoSolidRow to VideoSolidRing the channels
// stand free.
const (
	VideoSolidCube = iota
	VideoSolidTetrahedron
	VideoSolidOctahedron
	VideoSolidDodecahedron
	VideoSolidIcosahedron
	VideoSolidPrism
	VideoSolidRow
	VideoSolidGrid
	VideoSolidRing
	VideoSolidSphere // closed again, of as many faces as asked for (videosphere.go)
)

var (
	videoSolidNames = []string{"cube", "tetrahedron", "octahedron", "dodecahedron", "icosahedron", "hexagonal prism", "row", "grid", "ring", "sphere"}
	videoSolidRing  = []string{"cube", "tetra", "octa", "dodec", "icosa", "prism", "row", "grid", "ring", "ball"}
)

// VideoSolid is the solid as the model's knobs have it.
type VideoSolid struct {
	Kind, Count int // Count is of those that stand free or are a sphere's, and 0 otherwise
	// Open is how far it is opened, and Shatter how far its pieces have flown, 1 being
	// where they are gone.
	Open, Shatter float64
}

// VideoSolidOf is the solid that the model's knobs ask for.
func VideoSolidOf(knob func(id string) float64) VideoSolid {
	s := VideoSolid{Kind: knobInt(knob(VideoCubeSolid)), Open: knob(VideoCubeOpen), Shatter: min(knob(VideoCubeShatter)/videoShatterFar, 1)}
	if s.Free() {
		s.Count = min(max(knobInt(knob(VideoCubeCount)), 1), videoCountMost)
	}
	if s.Kind == VideoSolidSphere {
		s.Count = min(max(knobInt(knob(VideoCubeSize)), videoSphereLeast), VideoSphereMost)
	}
	return s
}

// videoSolidAt is VideoSolidOf with the knobs' values in the model's order.
func videoSolidAt(values []float64) VideoSolid {
	return VideoSolidOf(func(id string) float64 {
		for i, v := range values {
			if videoSolidKnobs[i].ID == id {
				return v
			}
		}
		return 0
	})
}

// Free reports whether the channels stand free, with no solid.
func (s VideoSolid) Free() bool { return videoSolidFree(s.Kind) }

func videoSolidFree(kind int) bool { return kind >= VideoSolidRow && kind <= VideoSolidRing }

// shape is the faces of a solid other than the cube, closed.
func (s VideoSolid) shape() []videoFace {
	if s.Kind == VideoSolidSphere {
		return videoSphereFaces(s.Count)
	}
	return videoSolidShapes()[s.Kind]
}

// Faces is how many pictures it has.
func (s VideoSolid) Faces() int {
	switch {
	case s.Free():
		return s.Count
	case s.Kind <= VideoSolidCube:
		return VideoCubeSides
	}
	return len(s.shape())
}

// videoFace is one of them: the point a across and b up is at mid+a*across+b*up.
type videoFace struct {
	mid, across, up [3]float64
	out             [3]float64   // the way it is turned, of length 1
	corners         [][2]float64 // a and b of each, counterclockwise as it is seen
	half            [2]float64   // the a and b at which its picture ends
}

func (f *videoFace) at(a, b float64) (p [3]float64) {
	for i := range p {
		p[i] = f.mid[i] + a*f.across[i] + b*f.up[i]
	}
	return p
}

// videoSolidReach is how far a solid's corners are from its middle, as a cube's of side 2.
const videoSolidReach = 1.7320508075688772

// videoSolidApart is how far OPEN moves a solid's faces out.
const videoSolidApart = 1.6

// faces are its faces as they stand, seen at turn, which only those that stand free are of.
func (s VideoSolid) faces(turn Turn) []videoFace {
	switch {
	case s.Free():
		return s.stands(turn)
	case s.Kind <= VideoSolidCube:
		return videoCubeOpened(s.Open).faces()
	}
	out := slices.Clone(s.shape())
	far, apart := 0., s.Open*videoSolidApart
	for i := range out {
		for k := range 3 {
			out[i].mid[k] += apart * out[i].out[k]
		}
		for _, c := range out[i].corners {
			far = max(far, vecLength(out[i].at(c[0], c[1])))
		}
	}
	// It is drawn smaller, to reach no farther than it does closed.
	wider := far / videoSolidReach
	for i := range out {
		f := &out[i]
		for k := range 3 {
			f.mid[k] /= wider
			f.across[k] /= wider
			f.up[k] /= wider
		}
	}
	return out
}

func vecLength(v [3]float64) float64 { return math.Sqrt(vecDot(v, v)) }

func vecDot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func vecCross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func vecScaled(a [3]float64, k float64) [3]float64 { return [3]float64{a[0] * k, a[1] * k, a[2] * k} }

// videoSolidShapes are the faces of the solids by VideoCubeSolid, closed.
var videoSolidShapes = sync.OnceValue(func() (out [VideoSolidPrism + 1][]videoFace) {
	type ring struct {
		high, wide float64
		count      int
		from       float64 // degrees to the right of the front
	}
	const in5 = 0.4472135954999579 // 1/sqrt 5
	for kind, rings := range map[int][]ring{
		VideoSolidOctahedron:   {{1, 0, 1, 0}, {0, 1, 4, 45}, {-1, 0, 1, 0}},
		VideoSolidIcosahedron:  {{1, 0, 1, 0}, {in5, 2 * in5, 5, 0}, {-in5, 2 * in5, 5, 36}, {-1, 0, 1, 0}},
		VideoSolidDodecahedron: {{0.7946544722917661, 0.6070619982066863, 5, 36}, {0.18759247408507987, 0.9822469463768459, 5, 36}, {-0.18759247408507987, 0.9822469463768459, 5, 0}, {-0.7946544722917661, 0.6070619982066863, 5, 0}},
		VideoSolidTetrahedron:  {{in3, in3 * math.Sqrt2, 2, 90}, {-in3, in3 * math.Sqrt2, 2, 0}},
		VideoSolidPrism:        {{in5, 2 * in5, 6, 30}, {-in5, 2 * in5, 6, 30}},
	} {
		var corners [][3]float64
		for _, r := range rings {
			for i := range r.count {
				s, c := math.Sincos((r.from + 360*float64(i)/float64(r.count)) * math.Pi / 180)
				corners = append(corners, vecScaled([3]float64{r.wide * s, r.high, r.wide * c}, videoSolidReach))
			}
		}
		out[kind] = videoSolidFaces(corners)
	}
	return out
})

const in3 = 0.5773502691896258 // 1/sqrt 3

// videoSolidFaces are the faces of the convex solid that has these corners: round its
// middle from the front to the right, and then its top and its bottom.
func videoSolidFaces(corners [][3]float64) (out []videoFace) {
	const near = 1e-6
	minus := func(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
	for i, p := range corners {
		for j := i + 1; j < len(corners); j++ {
			for k := j + 1; k < len(corners); k++ {
				n := vecCross(minus(corners[j], p), minus(corners[k], p))
				n = vecScaled(n, 1/vecLength(n))
				if vecDot(n, p) < 0 {
					n = vecScaled(n, -1)
				}
				var on [][3]float64
				outside := false
				for _, q := range corners {
					d := vecDot(n, minus(q, p))
					outside = outside || d > near
					if math.Abs(d) < near {
						on = append(on, q)
					}
				}
				if outside || slices.ContainsFunc(out, func(f videoFace) bool { return vecDot(f.out, n) > 1-near }) {
					continue
				}
				out = append(out, videoSolidFace(n, on))
			}
		}
	}
	around := func(f videoFace) float64 {
		if math.Abs(f.out[1]) > 1-near {
			return 0
		}
		return math.Mod(math.Atan2(f.out[0], f.out[2])+2*math.Pi+near, 2*math.Pi)
	}
	slices.SortFunc(out, func(a, b videoFace) int {
		for _, d := range []float64{math.Abs(a.out[1]) - math.Abs(b.out[1]), around(a) - around(b), b.out[1] - a.out[1]} {
			if math.Abs(d) > near {
				return cmp.Compare(d, 0)
			}
		}
		return 0
	})
	return out
}

// videoSolidFace is the face turned to out with these corners, its picture upright.
func videoSolidFace(out [3]float64, corners [][3]float64) videoFace {
	f := videoFace{out: out}
	for _, c := range corners {
		for k := range 3 {
			f.mid[k] += c[k] / float64(len(corners))
		}
	}
	up := [3]float64{0, 1, 0}
	if math.Abs(out[1]) > 1-1e-6 { // the top's is away from the front, the bottom's toward it
		up = [3]float64{0, 0, -math.Copysign(1, out[1])}
	}
	for k, d := 0, vecDot(up, out); k < 3; k++ {
		f.up[k] = up[k] - d*out[k]
	}
	f.up = vecScaled(f.up, 1/vecLength(f.up))
	f.across = vecCross(f.up, out)
	most := 0.
	for _, c := range corners {
		from := [3]float64{c[0] - f.mid[0], c[1] - f.mid[1], c[2] - f.mid[2]}
		at := [2]float64{vecDot(from, f.across), vecDot(from, f.up)}
		f.corners = append(f.corners, at)
		most = max(most, math.Abs(at[0]), math.Abs(at[1]))
	}
	slices.SortFunc(f.corners, func(a, b [2]float64) int { return cmp.Compare(math.Atan2(a[1], a[0]), math.Atan2(b[1], b[0])) })
	f.half = [2]float64{most, most}
	return f
}

// faces are the cube's.
func (v videoCube) faces() []videoFace {
	out := make([]videoFace, VideoCubeSides)
	for face := range out {
		f := &out[face]
		f.mid = v.place(face, 0, 0)
		a, b := v.place(face, 1, 0), v.place(face, 0, 1)
		for k := range 3 {
			f.across[k], f.up[k] = a[k]-f.mid[k], b[k]-f.mid[k]
		}
		f.out = vecScaled(vecCross(f.across, f.up), v.wider*v.wider)
		f.corners, f.half = videoCubeCorners[:], [2]float64{1, 1}
	}
	return out
}

// Where the channels stand that stand free: how far to the sides and up they reach, and
// how large a picture is for the room it has, which its rim may overlap.
const (
	videoStandWide = 2.4
	videoStandHigh = 1.5
	videoStandMost = 1.3
	videoStandRoom = 0.42 // of the way to the next beside it
	videoStandRise = 0.52 // and above it
	videoCountMost = 12
)

// stands are the pictures of the channels that stand free, each square to the eye.
func (s VideoSolid) stands(turn Turn) []videoFace {
	n := float64(s.Count)
	var at [][3]float64
	size := videoStandMost
	switch s.Kind {
	case VideoSolidRing:
		size = min(size, 0.9)
		far := videoStandWide - size
		if s.Count == 1 {
			far = 0
		} else {
			size = min(size, 2*far*math.Sin(math.Pi/n)*videoStandRoom)
		}
		for i := range s.Count {
			si, co := math.Sincos(2 * math.Pi * float64(i) / n)
			at = append(at, [3]float64{far * si, 0, far * co})
		}
	default:
		columns, rows := s.Count, 1
		if s.Kind == VideoSolidGrid {
			columns = int(math.Round(math.Sqrt(n * videoStandWide / videoStandHigh / 1.2)))
			rows = (s.Count + columns - 1) / columns
		}
		size = min(size, videoStandWide/(float64(columns-1)/(2*videoStandRoom)+1), videoStandHigh/(float64(rows-1)/(2*videoStandRise)+1))
		for i := range s.Count {
			row := i / columns
			here := min(columns, s.Count-row*columns)
			at = append(at, [3]float64{(float64(i%columns) - float64(here-1)/2) * size / videoStandRoom, (float64(rows-1)/2 - float64(row)) * size / videoStandRise, 0})
		}
	}
	size /= 1 + s.Open // OPEN gives each more room
	back := turn.Back()
	out := make([]videoFace, len(at))
	const wide = insideAspect
	for i := range out {
		out[i] = videoFace{
			mid: at[i], across: back.Of([3]float64{size, 0, 0}), up: back.Of([3]float64{0, size, 0}), out: back.Of([3]float64{0, 0, 1}),
			corners: [][2]float64{{-wide, -1}, {wide, -1}, {wide, 1}, {-wide, 1}}, half: [2]float64{wide, 1},
		}
	}
	return out
}

// inside is how far a solid's nearest face is from its middle.
func (s VideoSolid) inside() float64 {
	if s.Kind <= VideoSolidCube || s.Free() {
		return 1
	}
	least := math.Inf(1)
	for _, f := range s.shape() {
		least = min(least, vecDot(f.mid, f.out))
	}
	return least
}

// Sight is how the camera behind a face has what is in the solid turned.
func (s VideoSolid) Sight(face int) Turn {
	f := VideoSolid{Kind: s.Kind, Count: s.Count}.faces(turnIdentity)[face]
	return Turn{f.across, f.up, f.out}
}

// VideoPressed is a press on one of the channels that stand free: the number of it, from 0,
// how far its middle is from the press, and half its height.
type VideoPressed struct {
	Face int
	Away [2]float64
	Size float64
}

// Pressed is the press at x, y of a view that see says where things are in, seen at turn,
// and whether one of those that stand free is there.
func (s VideoSolid) Pressed(turn Turn, see measure.Project, x, y float64) (out VideoPressed, on bool) {
	if !s.Free() {
		return out, false
	}
	least := 1.
	for i, f := range s.faces(turn) {
		mx, my, ok := see(measure.P(f.mid))
		ux, uy, seen := see(measure.P(f.at(0, 1)))
		if size := math.Hypot(ux-mx, uy-my); ok && seen && size > 0 {
			if away := max(math.Abs(x-mx), math.Abs(y-my)) / size; away < least {
				out, on, least = VideoPressed{Face: i, Away: [2]float64{mx - x, my - y}, Size: size}, true, away
			}
		}
	}
	return out, on
}

// FaceAt is the face at x, y of such a view, and whether one is there: of those turned to
// the eye, the one whose middle is nearest.
func (s VideoSolid) FaceAt(turn Turn, see measure.Project, x, y float64) (face int, on bool) {
	least := math.Inf(1)
	for i, f := range s.faces(turn) {
		if turn.Of(f.out)[2] <= 0 {
			continue
		}
		mx, my, ok := see(measure.P(f.mid))
		ux, uy, seen := see(measure.P(f.at(0, f.half[1])))
		ax, ay, across := see(measure.P(f.at(f.half[0], 0)))
		size := max(math.Hypot(ux-mx, uy-my), math.Hypot(ax-mx, ay-my))
		if away := math.Hypot(x-mx, y-my); ok && seen && across && away < least && away <= size {
			face, on, least = i, true, away
		}
	}
	return face, on
}

// VideoSheet is how the pictures of a solid's faces lie side by side in one: so many
// columns and rows, each so many pixels wide and high.
type VideoSheet struct{ Columns, Rows, Wide, High int }

// Sheet is the solid's.
func (s VideoSolid) Sheet() VideoSheet {
	n := s.Faces()
	columns := int(math.Ceil(math.Sqrt(float64(n))))
	out := VideoSheet{Columns: columns, Rows: (n + columns - 1) / columns}
	switch {
	case n <= 2:
		out.High = 720
	case n <= 6:
		out.High = 512
	case n <= 12:
		out.High = 384
	default:
		out.High = 320
	}
	out.Wide = out.High
	if s.Free() {
		out.Wide = out.High * InsideWide / InsideHigh
	}
	return out
}

// Tile is face's part of such a picture wide by high, from the top.
func (s VideoSheet) Tile(face, wide, high int) image.Rectangle {
	column, row := face%s.Columns, face/s.Columns
	return image.Rect(column*wide/s.Columns, row*high/s.Rows, (column+1)*wide/s.Columns, (row+1)*high/s.Rows)
}

// place is where u and v of face's own picture are in the one of all.
func (s VideoSheet) place(face int, u, v float64) (float64, float64) {
	// Half a pixel in, or the next one's is seen along the edge.
	const insetU, insetV = 1.5 / InsideWide, 1. / InsideHigh
	column, row := face%s.Columns, face/s.Columns
	return (float64(column)+u)/float64(s.Columns) + insetU*(1-2*u), (float64(s.Rows-1-row)+v)/float64(s.Rows) + insetV*(1-2*v)
}

// Skin is the faces with shows on them. turn is how the solid is seen, which only
// VideoCubeWindow and VideoCubeFree are of. aspect is the picture's shape: a face has the
// middle of one that is the same on each.
func (s VideoSolid) Skin(shows int, turn Turn, aspect float64) (out geom.Skin) {
	pieces, sheet := s.pieces(turn), s.Sheet()
	parts := 1
	if shows == VideoCubeWindow { // a picture is straight on a triangle only as it is seen
		if parts = 12; s.Shatter > 0 {
			parts = 3
		}
	}
	if s.Free() { // each is laid over those behind it
		slices.SortStableFunc(pieces, func(a, b videoPiece) int { return cmp.Compare(turn.Of(a.mid)[2], turn.Of(b.mid)[2]) })
	}
	for i := range pieces {
		piece := &pieces[i]
		f := piece.of
		add := func(a, b float64) uint16 {
			u, v := (1+a/f.half[0])/2, (1+b/f.half[1])/2
			switch shows {
			case VideoCubeSame:
				u = 0.5 + (u-0.5)*min(1, 1/aspect)
				v = 0.5 + (v-0.5)*min(1, aspect)
			case VideoCubeWindow:
				q := turn.Of(f.at(a, b))
				larger := InsideEye * videoCubeSpan / max(InsideEye*videoCubeSpan-q[2], 0.1)
				u = 0.5 + q[0]*larger/videoCubeSpan/insideAspect/2
				v = 0.5 + q[1]*larger/videoCubeSpan/2
			default:
				u, v = sheet.place(piece.face, u, v)
			}
			return out.Add(piece.at(a, b), u, v)
		}
		if parts == 1 {
			var ends []uint16
			for _, c := range piece.corners {
				ends = append(ends, add(c[0], c[1]))
			}
			for k := 1; k+1 < len(ends); k++ {
				out.Triangles = append(out.Triangles, ends[0], ends[k], ends[k+1])
			}
			continue
		}
		for k := 1; k+1 < len(piece.corners); k++ {
			videoTriangle(&out, parts, [3][2]float64{piece.corners[0], piece.corners[k], piece.corners[k+1]}, add)
		}
	}
	return out
}

// videoTriangle adds the triangle at in parts a side.
func videoTriangle(out *geom.Skin, parts int, at [3][2]float64, add func(a, b float64) uint16) {
	var below []uint16
	for row := range parts + 1 { // from the first corner to the other two
		var here []uint16
		for i := range row + 1 {
			far, along := float64(row)/float64(parts), float64(i)/float64(parts)
			here = append(here, add(
				at[0][0]+(at[1][0]-at[0][0])*(far-along)+(at[2][0]-at[0][0])*along,
				at[0][1]+(at[1][1]-at[0][1])*(far-along)+(at[2][1]-at[0][1])*along))
		}
		for i := range below {
			out.Triangles = append(out.Triangles, below[i], here[i], here[i+1])
			if i > 0 {
				out.Triangles = append(out.Triangles, below[i-1], here[i], below[i])
			}
		}
		below = here
	}
}

// lines are the edges of the faces, a little outside them, each face's in turn.
func (s VideoSolid) lines() (out geom.Lines) {
	const outside = 1.01
	if s.Free() { // these have none, and are framed as the cube is
		for i := range 8 {
			for k := range 3 {
				out.Vertices = append(out.Vertices, float32(2*(i>>k&1)-1)*outside)
			}
		}
		return out
	}
	for _, piece := range s.pieces(turnIdentity) {
		from := uint16(len(out.Vertices) / 3) //nolint:gosec // a thousand at most
		for _, c := range piece.corners {
			for _, v := range piece.at(c[0], c[1]) {
				out.Vertices = append(out.Vertices, float32(v*outside))
			}
		}
		for i := range piece.corners {
			next := (i + 1) % len(piece.corners)
			if piece.rim(i, next) {
				out.Indices = append(out.Indices, from+uint16(i), from+uint16(next)) //nolint:gosec // as above
			}
		}
	}
	return out
}
