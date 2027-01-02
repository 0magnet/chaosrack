package attractor

import (
	"math"
	"testing"
)

// Closed, the faces make a cube of side 2 with each turned out, and opened they lie flat
// side by side.
func TestTheVideoCubeFoldsAndOpens(t *testing.T) {
	closed, flat := videoCubeOpened(0), videoCubeOpened(1)
	for face := range VideoCubeSides {
		sight := VideoSolid{}.Sight(face)
		if back := sight.After(sight.Back()); math.Abs(back[0][0]-1)+math.Abs(back[1][1]-1)+math.Abs(back[2][2]-1) > 1e-9 {
			t.Errorf("face %d's camera is not upright: %v", face, sight)
		}
		r, u, n := sight[0], sight[1], sight[2]
		if cross := r[1]*u[2] - r[2]*u[1]; math.Abs(cross-n[0]) > 1e-9 {
			t.Errorf("face %d is seen as in a mirror", face)
		}
		for _, at := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			for _, v := range closed.place(face, at[0], at[1]) {
				if math.Abs(math.Abs(v)-1) > 1e-9 {
					t.Errorf("face %d has a corner at %v", face, closed.place(face, at[0], at[1]))
				}
			}
			if p := flat.place(face, at[0], at[1]); math.Abs(p[2]) > 1e-9 {
				t.Errorf("face %d is not flat when open: %v", face, p)
			}
		}
	}
	for open := 0.; open <= 1; open += 0.05 {
		for _, p := range linesFigure(VideoSolid{Open: open}.lines()).Points {
			if far := math.Hypot(math.Hypot(p[0], p[1]), p[2]); far > 1.76 {
				t.Errorf("opened by %.2f it reaches %.2f from its middle", open, far)
			}
		}
	}
	mids := map[[2]int]bool{}
	for face := range VideoCubeSides {
		p, wider := flat.place(face, 0, 0), flat.wider
		mids[[2]int{int(math.Round(p[0] * wider)), int(math.Round(p[1] * wider))}] = true
	}
	for _, at := range [][2]int{{-1, 0}, {1, 0}, {3, 0}, {-3, 0}, {-1, 2}, {-1, -2}} {
		if !mids[at] {
			t.Errorf("no face at %v of the cross: %v", at, mids)
		}
	}
}

// Seen through the faces, a point of the model is on the face where the line of sight to
// it goes through, whichever way the cube is turned.
func TestTheVideoCubeAsAWindow(t *testing.T) {
	turn := TurnOf([3]float64{-0.4, 0.6, 0.1})
	skin := VideoSolid{}.Skin(VideoCubeWindow, turn, 1)
	eye := InsideEye * videoCubeSpan
	for i := 0; i+4 < len(skin.Vertices); i += 5 {
		v := skin.Vertices[i : i+5]
		p := turn.Of([3]float64{float64(v[0]), float64(v[1]), float64(v[2])})
		// The line from the eye through p, where it is as far off as the cube's middle.
		k := eye / (eye - p[2])
		x, y := (float64(v[3])-0.5)*2*insideAspect*videoCubeSpan, (float64(v[4])-0.5)*2*videoCubeSpan
		if math.Hypot(x-p[0]*k, y-p[1]*k) > 1e-5 {
			t.Fatalf("%v has the picture's %v %v", p, x, y)
		}
		if v[3] < 0 || v[3] > 1 || v[4] < 0 || v[4] > 1 {
			t.Fatalf("%v is outside the picture: %v", p, v[3:])
		}
	}
}

// Three faces at most of a closed cube are seen, and all of an open one.
func TestTheVideoCubeHidesItsBack(t *testing.T) {
	fig := linesFigure(VideoSolid{}.lines())
	if n := len(VideoCubeSeen(fig, videoCubeKnobs(0, 0), TurnOf([3]float64{-0.4, 0.6, 0})).Edges); n != 24 {
		t.Errorf("%d ends of edges on three faces", n)
	}
	if n := len(VideoCubeSeen(fig, videoCubeKnobs(0, 0), turnIdentity).Edges); n != 8 {
		t.Errorf("%d ends of edges on the front face", n)
	}
	if n := len(VideoCubeSeen(fig, videoCubeKnobs(0.5, 0), turnIdentity).Edges); n != 48 {
		t.Errorf("%d ends of edges opened", n)
	}
}

const videoCubeEnds = 8 // of the edges of a face

// videoCubeKnobs has the cube opened by open and EDGES at edges.
func videoCubeKnobs(open, edges float64) func(id string) float64 {
	return func(id string) float64 {
		return map[string]float64{VideoCubeOpen: open, VideoCubeEdges: edges, VideoCubeLevel: 70}[id]
	}
}

// With EDGES on through none is hidden, and at LEVEL 0 none is drawn.
func TestTheVideoCubeHasItsEdgesSeenThroughIt(t *testing.T) {
	fig, _ := StaticFigure(VideoCubeModel, 0)
	front := len(VideoCubeSeen(fig, videoCubeKnobs(0, 0), turnIdentity).Edges)
	through := VideoCubeSeen(fig, videoCubeKnobs(0, 1), turnIdentity)
	if front != videoCubeEnds || len(through.Edges) != videoCubeEnds*VideoCubeSides || len(through.Colors) != len(fig.Points) {
		t.Errorf("%d ends in front, %d through, and %d colors of %d", front, len(through.Edges), len(through.Colors), len(fig.Points))
	}
	if dark := VideoCubeSeen(fig, func(string) float64 { return 0 }, turnIdentity); len(dark.Edges) != 0 {
		t.Errorf("%d ends at level 0", len(dark.Edges))
	}
}
