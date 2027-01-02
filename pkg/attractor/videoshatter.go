package attractor

import "math"

// SHATTER: the faces of the Video Solids break into pieces, which fly out as they turn
// and are gone at the far end. Where a piece is depends on the knob alone.

// videoShatterFar is where the knob is at its far end, a little before its stop.
const videoShatterFar = 0.97

// videoShatterPieces is about how many pieces a cube's face has.
const videoShatterPieces = 13

// videoPiece is a part of a face, or the whole of it.
type videoPiece struct {
	of      *videoFace
	face    int
	corners [][2]float64
	mid     [3]float64 // where its middle is now
	// flown is how it has turned and shrunk about its middle, which was at from.
	flown bool
	turn  Turn
	from  [3]float64
}

// at is where the point a across and b up its face is with it.
func (p *videoPiece) at(a, b float64) [3]float64 {
	q := p.of.at(a, b)
	if !p.flown {
		return q
	}
	for i := range q {
		q[i] -= p.from[i]
	}
	q = p.turn.Of(q)
	for i := range q {
		q[i] += p.mid[i]
	}
	return q
}

// rim reports whether the side between two of its corners is on an edge of its face.
func (p *videoPiece) rim(i, j int) bool {
	a, b := p.corners[i], p.corners[j]
	for k, c := range p.of.corners {
		d := p.of.corners[(k+1)%len(p.of.corners)]
		off := func(q [2]float64) float64 { return math.Abs((d[0]-c[0])*(q[1]-c[1]) - (d[1]-c[1])*(q[0]-c[0])) }
		if off(a) < 1e-9 && off(b) < 1e-9 {
			return true
		}
	}
	return false
}

// pieces are the faces seen at turn, whole or in pieces.
func (s VideoSolid) pieces(turn Turn) (out []videoPiece) {
	faces := s.faces(turn)
	for i := range faces {
		f := &faces[i]
		if s.Shatter <= 0 {
			out = append(out, videoPiece{of: f, face: i, corners: f.corners, mid: f.mid})
			continue
		}
		for k, corners := range videoShards(f, i, max(videoShatterPieces*VideoCubeSides/len(faces), 7)) {
			out = append(out, videoPieceFlown(f, i, k, corners, s.Shatter))
		}
	}
	return out
}

// videoChance is a number from 0 to 1 that is always the same for the same a, b and c.
func videoChance(a, b, c int) float64 {
	v := math.Sin(float64(a)*12.9898+float64(b)*78.233+float64(c)*37.719+1) * 43758.5453
	return v - math.Floor(v)
}

// videoShards breaks face f, which is number face, into about count pieces: what of it is
// nearer to one of so many places than to the others.
func videoShards(f *videoFace, face, count int) (out [][][2]float64) {
	var places [][2]float64
	for i := range count {
		// Golden angles spread them, and a little chance keeps them from a pattern.
		r, a := math.Sqrt((float64(i)+0.3+0.6*videoChance(face, i, 0))/float64(count)), 2.399963*float64(i)+6.283*videoChance(face, 0, 1)
		places = append(places, [2]float64{f.half[0] * r * math.Cos(a), f.half[1] * r * math.Sin(a)})
	}
	for i, p := range places {
		left := f.corners
		for j, q := range places {
			if i == j || len(left) == 0 {
				continue
			}
			nx, ny := q[0]-p[0], q[1]-p[1]
			most := (q[0]*q[0] + q[1]*q[1] - p[0]*p[0] - p[1]*p[1]) / 2
			left = videoCutOff(left, func(c [2]float64) float64 { return c[0]*nx + c[1]*ny - most })
		}
		if len(left) > 2 {
			out = append(out, left)
		}
	}
	return out
}

// videoCutOff is the part of the convex corners where over is not above 0.
func videoCutOff(corners [][2]float64, over func(c [2]float64) float64) (out [][2]float64) {
	for i, c := range corners {
		d := corners[(i+1)%len(corners)]
		oc, od := over(c), over(d)
		if oc <= 0 {
			out = append(out, c)
		}
		if oc < 0 && od > 0 || oc > 0 && od < 0 {
			k := oc / (oc - od)
			out = append(out, [2]float64{c[0] + (d[0]-c[0])*k, c[1] + (d[1]-c[1])*k})
		}
	}
	return out
}

// videoPieceFlown is piece k of face f with these corners, flown as far as t.
func videoPieceFlown(f *videoFace, face, k int, corners [][2]float64, t float64) videoPiece {
	var mid [2]float64
	for _, c := range corners {
		mid[0] += c[0] / float64(len(corners))
		mid[1] += c[1] / float64(len(corners))
	}
	p := videoPiece{of: f, face: face, corners: corners, flown: true, from: f.at(mid[0], mid[1])}
	size := vecLength(f.up) * f.half[1]
	along, out := t*(0.5+videoChance(face, k, 2)), t*size*(0.5+1.5*videoChance(face, k, 3))
	for i := range 3 {
		p.mid[i] = p.from[i] + along*(mid[0]*f.across[i]+mid[1]*f.up[i]) + out*f.out[i]
	}
	about := [3]float64{videoChance(face, k, 4) - 0.5, videoChance(face, k, 5) - 0.5, videoChance(face, k, 6) - 0.5}
	p.turn = turnAbout(about, t*(1.5+4*videoChance(face, k, 7)))
	for i := range p.turn {
		p.turn[i] = vecScaled(p.turn[i], 1-t*t*t)
	}
	return p
}

// turnAbout is a turn about axis by angle, in radians.
func turnAbout(axis [3]float64, angle float64) (out Turn) {
	axis = vecScaled(axis, 1/max(vecLength(axis), 1e-9))
	s, c := math.Sincos(angle)
	for j := range 3 {
		unit := [3]float64{}
		unit[j] = 1
		side := vecCross(axis, unit)
		for i := range 3 {
			out[i][j] = c*unit[i] + s*side[i] + (1-c)*axis[j]*axis[i]
		}
	}
	return out
}
