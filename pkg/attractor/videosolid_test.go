package attractor

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/measure"
)

// videoSolidsAll are the solids that a model can be in.
var videoSolidsAll = []int{VideoSolidCube, VideoSolidTetrahedron, VideoSolidOctahedron, VideoSolidDodecahedron, VideoSolidIcosahedron, VideoSolidPrism}

// Each solid has its faces, regular ones all alike, with an upright picture on each that
// is not stretched and not seen as in a mirror, and the first is at the front.
func TestTheVideoSolidsHaveTheirFaces(t *testing.T) {
	sides := map[int][2]int{VideoSolidCube: {6, 4}, VideoSolidTetrahedron: {4, 3}, VideoSolidOctahedron: {8, 3}, VideoSolidDodecahedron: {12, 5}, VideoSolidIcosahedron: {20, 3}, VideoSolidPrism: {8, 0}}
	for kind, want := range sides {
		s := VideoSolid{Kind: kind}
		faces := s.faces(turnIdentity)
		if len(faces) != want[0] || s.Faces() != want[0] {
			t.Errorf("%s has %d faces", videoSolidNames[kind], len(faces))
		}
		if around := math.Atan2(faces[0].out[0], faces[0].out[2]); math.Abs(around) > 1e-6 {
			t.Errorf("%s has its first face at %v", videoSolidNames[kind], faces[0].out)
		}
		for i, f := range faces {
			if want[1] > 0 && len(f.corners) != want[1] || want[1] == 0 && len(f.corners) != map[bool]int{true: 4, false: 6}[i < 6] {
				t.Errorf("%s: face %d has %d corners", videoSolidNames[kind], i, len(f.corners))
			}
			if c := vecCross(f.across, f.up); vecDot(c, f.out) < 1-1e-6 || math.Abs(vecLength(f.across)-1) > 1e-6 || math.Abs(vecLength(f.up)-1) > 1e-6 {
				t.Errorf("%s: face %d has its picture along %v and %v", videoSolidNames[kind], i, f.across, f.up)
			}
			if math.Abs(f.across[1]) > 1e-9 || f.up[1] < -1e-9 {
				t.Errorf("%s: face %d has no upright picture", videoSolidNames[kind], i)
			}
			for _, c := range f.corners {
				if far := vecLength(f.at(c[0], c[1])); math.Abs(far-videoSolidReach) > 1e-6 {
					t.Errorf("%s: a corner is %.3f from the middle", videoSolidNames[kind], far)
				}
				if math.Abs(c[0]) > f.half[0]+1e-9 || math.Abs(c[1]) > f.half[1]+1e-9 {
					t.Errorf("%s: face %d has a corner without a picture", videoSolidNames[kind], i)
				}
			}
		}
	}
}

// However far a solid is opened it reaches no farther, so that no knob asks for another view.
func TestTheVideoSolidsOpenWhereTheyAre(t *testing.T) {
	for _, kind := range videoSolidsAll {
		for open := 0.; open <= 1; open += 0.25 {
			for _, p := range linesFigure(VideoSolid{Kind: kind, Open: open}.lines()).Points {
				if far := vecLength(p); far > 1.76 {
					t.Errorf("%s opened by %v reaches %.2f", videoSolidNames[kind], open, far)
				}
			}
		}
	}
}

// Each face has its own part of the picture of all, and no more of it than that.
func TestTheVideoSolidsFacesHaveTheirTiles(t *testing.T) {
	for kind := range VideoSolidRing + 1 {
		s := VideoSolid{Kind: kind}
		if s.Free() {
			s.Count = videoCountMost
		}
		sheet, seen := s.Sheet(), map[[2]int]bool{}
		for face := range s.Faces() {
			at := sheet.Tile(face, 1000, 1000)
			seen[[2]int{at.Min.X, at.Min.Y}] = true
			u, v := sheet.place(face, 0.5, 0.5)
			if mid := at.Min.Add(at.Max).Div(2); math.Abs(u*1000-float64(mid.X)) > 2 || math.Abs((1-v)*1000-float64(mid.Y)) > 2 {
				t.Errorf("%s: face %d reads %v %v, and its part is %v", videoSolidNames[kind], face, u, v, at)
			}
		}
		if len(seen) != s.Faces() {
			t.Errorf("%s: %d parts for %d faces", videoSolidNames[kind], len(seen), s.Faces())
		}
		skin := s.Skin(VideoCubeChannels, turnIdentity, 1)
		if len(skin.Triangles) == 0 || int(slices.Max(skin.Triangles)) >= len(skin.Vertices)/5 {
			t.Errorf("%s has no good mesh", videoSolidNames[kind])
		}
	}
	if s := (VideoSolid{}).Sheet(); s.Columns != 3 || s.Rows != 2 || s.Wide != 512 || s.High != 512 {
		t.Errorf("the cube's pictures lie otherwise than they did: %+v", s)
	}
}

// Those that stand free are square to the eye at any turn, and a press on one finds it.
func TestTheVideoChannelsStandFree(t *testing.T) {
	flat := func(p measure.P) (x, y float64, ok bool) { return 400 + 100*p[0], 300 - 100*p[1], true }
	for _, kind := range []int{VideoSolidRow, VideoSolidGrid, VideoSolidRing} {
		for count := 1; count <= videoCountMost; count++ {
			s := VideoSolid{Kind: kind, Count: count}
			for _, turn := range []Turn{turnIdentity, TurnOf([3]float64{0.5, 0.9, 0.2})} {
				faces := s.faces(turn)
				if len(faces) != count {
					t.Fatalf("%d stand in the %s of %d", len(faces), videoSolidNames[kind], count)
				}
				for i, f := range faces {
					if a, b := turn.Of(f.across), turn.Of(f.up); math.Abs(a[1])+math.Abs(a[2])+math.Abs(b[0])+math.Abs(b[2]) > 1e-9 {
						t.Errorf("%s: number %d is not square to the eye", videoSolidNames[kind], i)
					}
					if kind == VideoSolidRing || turn != turnIdentity {
						continue
					}
					x, y, _ := flat(measure.P(f.mid))
					if p, on := s.Pressed(turn, flat, x+3, y-2); !on || p.Face != i || math.Hypot(p.Away[0]+3, p.Away[1]-2) > 1e-9 {
						t.Errorf("%s of %d: a press on number %d is %+v", videoSolidNames[kind], count, i, p)
					}
				}
			}
		}
	}
	if p, on := (VideoSolid{Kind: VideoSolidRow, Count: 3}).Pressed(turnIdentity, flat, 400, 5); on {
		t.Errorf("a press on nothing is %+v", p)
	}
	if p, on := (VideoSolid{}).Pressed(turnIdentity, flat, 400, 300); on {
		t.Errorf("a press on the cube is %+v", p)
	}
}

// A drag on one that stands at the rim of the view tilts it, and one at its own rim rolls it.
func TestAHandOnAChannelThatStandsFree(t *testing.T) {
	v := InsideView{Size: 100, ByRack: true}
	for _, rim := range []bool{false, true} {
		var d InsideHand
		p := VideoPressed{Away: [2]float64{-2, 1}, Size: 60}
		want := 1
		if rim {
			p.Away, want = [2]float64{0, 55}, 2
		}
		d.Begin(v, 780, 300, 800, 600)
		d.Onto(p)
		deg := d.Turned(v, "globe", turnIdentity, 790, 300)
		if math.Abs(deg[want]) < 5 || math.Abs(deg[3-want]) > 0.01 {
			t.Errorf("rim %v: it is turned by %v", rim, deg)
		}
	}
}

// SHATTER's pieces are a face between them, stand where they did at 0, are in the same
// place at the same knob, and are gone at the far end.
func TestTheVideoSolidsShatter(t *testing.T) {
	area := func(corners [][2]float64) (sum float64) {
		for i, c := range corners {
			d := corners[(i+1)%len(corners)]
			sum += (c[0]*d[1] - c[1]*d[0]) / 2
		}
		return sum
	}
	for _, kind := range []int{VideoSolidCube, VideoSolidIcosahedron, VideoSolidPrism} {
		whole := VideoSolid{Kind: kind}
		s := VideoSolid{Kind: kind, Shatter: 1e-7}
		sum, count := map[int]float64{}, map[int]int{}
		for _, p := range s.pieces(turnIdentity) {
			sum[p.face] += area(p.corners)
			count[p.face]++
			for _, c := range p.corners {
				if a, b := p.at(c[0], c[1]), p.of.at(c[0], c[1]); math.Abs(a[0]-b[0])+math.Abs(a[1]-b[1])+math.Abs(a[2]-b[2]) > 1e-4 {
					t.Fatalf("%s: a piece begins at %v, not %v", videoSolidNames[kind], a, b)
				}
			}
		}
		for i, f := range whole.faces(turnIdentity) {
			if math.Abs(sum[i]-area(f.corners)) > 1e-6 || count[i] < 4 {
				t.Errorf("%s: %d pieces of face %d are %.4f of %.4f", videoSolidNames[kind], count[i], i, sum[i], area(f.corners))
			}
		}
		s.Shatter = 0.6
		if a, b := s.Skin(VideoCubeChannels, turnIdentity, 1), s.Skin(VideoCubeChannels, turnIdentity, 1); fmt.Sprint(a) != fmt.Sprint(b) {
			t.Errorf("%s: the pieces are not where they were", videoSolidNames[kind])
		}
		s.Shatter = 1
		for _, p := range s.pieces(turnIdentity) {
			if a, b := p.at(p.corners[0][0], p.corners[0][1]), p.at(p.corners[1][0], p.corners[1][1]); math.Abs(a[0]-b[0])+math.Abs(a[1]-b[1])+math.Abs(a[2]-b[2]) > 1e-9 {
				t.Errorf("%s: a piece is still there at the far end", videoSolidNames[kind])
			}
		}
	}
}

// Every time SHATTER passes its far end the faces take the next channel that is on, and a
// face whose channel has nothing on stays empty.
func TestShatterGivesTheNextChannel(t *testing.T) {
	on := func(c int) bool { return c < 3 || c == 7 }
	var f VideoFaces
	at := func(shatter float64) []int {
		f.Follow(VideoSolid{Shatter: shatter}, false, false, true, turnIdentity, on)
		return slices.Clone(f.Channels)
	}
	for _, v := range []struct {
		shatter float64
		want    []int
	}{
		{0, []int{0, 1, 2, 3, 4, 5}}, {0.9, []int{0, 1, 2, 3, 4, 5}}, {1, []int{1, 2, 7, 3, 4, 5}}, {0.97, []int{1, 2, 7, 3, 4, 5}}, {1, []int{1, 2, 7, 3, 4, 5}},
		{0, []int{1, 2, 7, 3, 4, 5}}, {1, []int{2, 7, 0, 3, 4, 5}},
	} {
		if got := at(v.shatter); !slices.Equal(got, v.want) {
			t.Errorf("at %v the faces have %v, want %v", v.shatter, got, v.want)
		}
	}
	if f.Linked(on) != 2 {
		t.Errorf("a link says %d", f.Linked(on))
	}
	linked := VideoFacesAt(2)
	linked.Follow(VideoSolid{Shatter: 1}, false, false, true, turnIdentity, on)
	if !slices.Equal(linked.Channels, f.Channels) {
		t.Errorf("a link has %v for %v", linked.Channels, f.Channels)
	}
	if f.Follow(VideoSolid{}, false, false, false, turnIdentity, on); !f.Follow(VideoSolid{Shatter: 1}, false, false, false, turnIdentity, on) || f.Passed != 2 {
		t.Error("with one channel on all the faces it is not that one that changes")
	}
}

// With ENDLESS on a solid turned round and round comes to every channel, none changes
// that can be seen, and at 0 each face has its own.
func TestTheEndlessSolid(t *testing.T) {
	for _, kind := range videoSolidsAll {
		for _, count := range []int{2, 7, VideoChannels} {
			on := func(c int) bool { return c < count }
			var f VideoFaces
			s, seen := VideoSolid{Kind: kind}, map[int]bool{}
			faces := s.faces(turnIdentity)
			was := []int(nil)
			for step := range 72 * 12 {
				turn := TurnOf([3]float64{0.35 * math.Sin(float64(step)/40), float64(step) * math.Pi / 36, 0})
				f.Follow(s, true, false, true, turn, on)
				for i, c := range f.Channels {
					// What an eye far to the side would see of it.
					visible := turn.Of(faces[i].out)[2] > -0.1
					if visible && was != nil && was[i] != c {
						t.Fatalf("%s with %d on: face %d changed while it was seen", videoSolidNames[kind], count, i)
					}
					if visible {
						seen[c] = true
					}
				}
				was = slices.Clone(f.Channels)
			}
			for c := range count {
				if !seen[c] {
					t.Errorf("%s with %d on never came to channel %d", videoSolidNames[kind], count, c+1)
				}
			}
			f.Follow(s, false, false, true, turnIdentity, on)
			for i, c := range f.Channels {
				if i != c {
					t.Errorf("%s: face %d has channel %d with ENDLESS off", videoSolidNames[kind], i+1, c+1)
				}
			}
		}
	}
}

// The faces of any solid, and those that stand free, are together as loud as one is.
func TestTheVideoSolidsAreHeard(t *testing.T) {
	for kind := range VideoSolidRing + 1 {
		s := VideoSolid{Kind: kind}
		if s.Free() {
			s.Count = 5
		}
		for _, angles := range [][3]float64{{}, {0.5, 1, 0}, {-0.4, 2.5, 0.3}} {
			var f VideoFaces
			turn := TurnOf(angles)
			f.Follow(s, false, false, true, turn, func(int) bool { return true })
			power := 0.
			for _, h := range f.Heard(s.Sound(turn, 1, 1)) {
				power += h.Level * h.Level
			}
			if power < 0.5 || power > 1+1e-9 {
				t.Errorf("%s at %v is heard at %.3f", videoSolidNames[kind], angles, power)
			}
		}
	}
	left := VideoSolid{Kind: VideoSolidRow, Count: 3}.Sound(turnIdentity, 1, 1)
	if left[0].Pan >= 0 || left[1].Pan != 0 || left[2].Pan <= 0 {
		t.Errorf("a row is heard at %v", left)
	}
}
