package billiard

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func TestRoomBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for room := range RoomCount {
		for _, bend := range []float64{0, 0.5, 1} {
			for _, start := range []float64{0, 0.5, 1} {
				for turn := 0.0; turn <= 360; turn += 45 {
					b := NewRoomBall()
					b.Room, b.Bend, b.Start, b.Turn, b.Tilt, b.Bounces = room, bend, start, turn, turn/2-90, RoomBouncesMax
					b.Advance(1e-3)
					b.Beam(&path)
					if n := path.Len(); n < 20 || n > 65535 {
						t.Errorf("%s: %d places", RoomNames[room], n)
					}
					for i := range path.Len() {
						v := path.Vertices[4*i:]
						r := math.Sqrt(dot3(Spot{float64(v[0]), float64(v[1]), float64(v[2])}, Spot{float64(v[0]), float64(v[1]), float64(v[2])}))
						if !(r < Extent) || !(v[3] >= 0 && v[3] <= 1) {
							t.Fatalf("%s %v %v %v: a place %v out", RoomNames[room], bend, start, turn, r)
						}
					}
				}
			}
		}
	}
}

// The sound has no jump where it comes round, whether the path comes home or
// not, and the tetrahedron's own path is a clear tone.
func TestRoomCycleIsTheBall(t *testing.T) {
	for room := range RoomCount {
		for _, turn := range []float64{0, 33} {
			b := NewRoomBall()
			b.Room, b.Bend, b.Start, b.Turn, b.Tilt = room, 0.5, 0.5, turn, turn
			c := b.Cycle()
			high := 0.0
			for i, p := range c.Places {
				if d := apart3(p, c.Places[(i+1)%len(c.Places)]); d > 0.12 {
					t.Fatalf("%s, turn %v: a jump of %v at %d of %d", RoomNames[room], turn, d, i, len(c.Places))
				}
				high = max(high, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
			}
			if math.Abs(high-1) > 1e-9 {
				t.Errorf("%s, turn %v: it reaches %v", RoomNames[room], turn, high)
			}
		}
	}
	b := NewRoomBall()
	b.Room, b.Bend, b.Start, b.Turn, b.Tilt = RoomTetrahedron, 0.5, 0.5, 0, 0
	if hz := b.Cycle().Hz; math.Abs(hz-cycleSpeed/(4*math.Sqrt(0.8))) > 1e-6 || b.Home() != 4 {
		t.Errorf("the tetrahedron's own path is %v Hz, home after %d", hz, b.Home())
	}
}

// What is nearer the viewer is brighter, from whichever side that is, and a
// note lights every twelfth stretch.
func TestRoomLights(t *testing.T) {
	b := NewRoomBall()
	b.View.Toward = Spot{0, 0, -1}
	if front, back := b.near(Spot{0, 0, -frameSide}), b.near(Spot{0, 0, frameSide}); front != 1 || back != farLight {
		t.Errorf("the near side has the light %v and the far one %v", front, back)
	}
	var path beampath.Path
	bright := func() (n int) {
		b.Beam(&path)
		for _, l := range path.Lights {
			if l > 1.2 {
				n++
			}
		}
		return n
	}
	still := bright()
	for range 30 {
		b.Press([]int{62}, nil) // D
		b.Advance(1.0 / 60)
	}
	if lit := bright(); lit <= still+10 {
		t.Errorf("a note lights %d places, and silence %d", lit, still)
	}
}

// A path that comes home is drawn closed, once round.
func TestRoomBeamClosesAtHome(t *testing.T) {
	b := NewRoomBall()
	b.Room, b.Bend, b.Start, b.Turn, b.Tilt = RoomTetrahedron, 0.5, 0.5, 0, 0
	var path beampath.Path
	b.Beam(&path)
	long := 0.0
	for i := 1; i < path.Len(); i++ {
		p, q := path.Vertices[4*i-4:], path.Vertices[4*i:]
		if path.Lights[i-1] > 0 && path.Lights[i] > 0 && p[3] == q[3] && q[3] < 0.85 && q[3] != float32(wallHue) {
			long += apart3(Spot{float64(p[0]), float64(p[1]), float64(p[2])}, Spot{float64(q[0]), float64(q[1]), float64(q[2])})
		}
	}
	if want := 4 * math.Sqrt(0.8) * roomScale(RoomTetrahedron); math.Abs(long-want) > 1e-3 {
		t.Errorf("%v of the path is drawn, want %v", long, want)
	}
}
