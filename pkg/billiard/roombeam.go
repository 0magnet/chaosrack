package billiard

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// RoomBouncesMax is the most of a RoomBall's Bounces.
const RoomBouncesMax = 400

// RoomBall is a room with a ball's path in it, at a panel's knobs.
type RoomBall struct {
	Listener *harmony.Listener
	Room     Room
	Bend     float64 // the room's shape, 0 to 1
	Start    float64 // where along the room's own line it starts, 0 to 1
	Turn     float64 // the way it goes first, about the upright, in degrees
	Tilt     float64 // and up, in degrees
	Bounces  int
	View     beampath.View // which side it is seen from, for the far side to be darker

	made   roomMade
	flight Flight
	edges  [][]Spot
	cycle  beampath.Cycle
	heard  float64
}

type roomMade struct {
	room                    Room
	bend, start, turn, tilt float64
	bounces                 int
	made                    bool
}

// NewRoomBall is a RoomBall that has heard nothing.
func NewRoomBall() *RoomBall {
	return &RoomBall{Listener: harmony.NewListener(), Room: RoomEllipsoid, Bend: 0.09, Start: 0.8, Turn: 38, Tilt: -63, Bounces: 300, View: beampath.ViewFront}
}

// Hear takes the next samples of the signal, rate a second.
func (b *RoomBall) Hear(x []float32, rate int) { b.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (b *RoomBall) Press(held, struck []int) { b.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (b *RoomBall) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (b *RoomBall) Advance(dt float64) {
	b.roll()
	b.heard = heardNext(b.Listener, dt, b.heard)
}

// roll works the path out, if a knob has moved.
func (b *RoomBall) roll() {
	now := roomMade{
		min(max(b.Room, 0), RoomCount-1), min(max(b.Bend, 0), 1), min(max(b.Start, 0), 1), b.Turn, b.Tilt,
		min(max(b.Bounces, 1), RoomBouncesMax), true,
	}
	if now == b.made {
		return
	}
	b.made = now
	p, d := now.room.Launch(now.bend, now.start, now.turn, now.tilt)
	b.flight = FlightOf(now.room, now.bend, p, d, now.bounces)
	b.edges = roomEdges(now.room, now.bend)
	b.cycle = cycleOf(b.flight.Spots, b.flight.Home, func(p Spot) Spot { return p }).Fitted()
}

// Home is after how many bounces the ball is back where it began, going the
// same way, or 0 if it is not in the bounces drawn.
func (b *RoomBall) Home() int {
	b.roll()
	return b.flight.Home
}

// roundPieces is how many pieces a round line of a room is drawn in.
const roundPieces = 96

// roundAt is a round line with its middle at mid, along the half widths a and b.
func roundAt(mid, a, b Spot) (out []Spot) {
	for i := range roundPieces + 1 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i%roundPieces) / roundPieces)
		out = append(out, along3(along3(mid, a, cos), b, sin))
	}
	return out
}

// roomEdges are the few lines that show a room, each a line of the beam.
func roomEdges(r Room, bend float64) [][]Spot {
	rounds := func(h Spot) [][]Spot {
		x, y, z := Spot{h[0]}, Spot{0, h[1]}, Spot{0, 0, h[2]}
		return [][]Spot{roundAt(Spot{}, x, y), roundAt(Spot{}, y, z), roundAt(Spot{}, z, x)}
	}
	switch r {
	case RoomBox:
		return boxEdges(BoxHalves(bend))
	case RoomTetrahedron:
		h, c := BoxHalves(bend), [4]Spot{}
		for i, sign := range tetrahedronCorners {
			c[i] = Spot{sign[0] * h[0], sign[1] * h[1], sign[2] * h[2]}
		}
		return [][]Spot{{c[0], c[1], c[2], c[0], c[3], c[1]}, {c[2], c[3]}}
	case RoomCapsule:
		radius := capsuleRadius(bend)
		half := Spot{1 - radius}
		out := [][]Spot{roundAt(half, Spot{0, radius}, Spot{0, 0, radius}), roundAt(Spot{-half[0]}, Spot{0, radius}, Spot{0, 0, radius})}
		for _, side := range []Spot{{0, radius}, {0, 0, radius}} {
			long := []Spot{}
			for i := range roundPieces + 1 {
				sin, cos := math.Sincos(2 * math.Pi * (float64(i)/roundPieces - 0.25))
				end := half[0]
				if i > roundPieces/2 {
					end = -end
				}
				if i == roundPieces/2+1 {
					long = append(long, along3(Spot{end}, side, 1))
				}
				long = append(long, along3(Spot{end + radius*cos}, side, sin))
			}
			out = append(out, append(long, long[0]))
		}
		return out
	}
	return rounds(EllipsoidHalves(bend))
}

func boxEdges(h Spot) [][]Spot {
	at := func(x, y, z float64) Spot { return Spot{x * h[0], y * h[1], z * h[2]} }
	return [][]Spot{
		{
			at(-1, -1, -1), at(1, -1, -1), at(1, 1, -1), at(-1, 1, -1), at(-1, -1, -1),
			at(-1, -1, 1), at(1, -1, 1), at(1, 1, 1), at(-1, 1, 1), at(-1, -1, 1),
		},
		{at(1, -1, -1), at(1, -1, 1)},
		{at(1, 1, -1), at(1, 1, 1)},
		{at(-1, 1, -1), at(-1, 1, 1)},
	}
}

// roomScale is the room's size in the picture. It is the same at every Bend,
// with room for the farthest corner from all sides.
func roomScale(r Room) float64 {
	switch r {
	case RoomBox, RoomTetrahedron:
		return frameSide / math.Sqrt(3)
	}
	return frameSide
}

const (
	// roomLight is the room's own light, faint beside the path's.
	roomLight = 0.4
	// roomUnderNote is the light of what no note lights. The far side of that is
	// darker still, so it is more than the flat table has.
	roomUnderNote = 0.45
	// farLight is the light of what is farthest from the viewer, against 1 for
	// the nearest: the swarm's (linedraw's uDepthCue).
	farLight = 0.25
)

// near is the light a place has by how near the viewer it is.
func (b *RoomBall) near(p Spot) float64 {
	return farLight + (1-farLight)*(1+min(max(dot3(p, b.View.Toward)/frameSide, -1), 1))/2
}

// Beam puts the room and the path now in path.
func (b *RoomBall) Beam(path *beampath.Path) {
	b.roll()
	path.Reset()
	scale := roomScale(b.made.room)
	place := func(p Spot) Spot { return Spot{scale * p[0], scale * p[1], scale * p[2]} }
	for _, edge := range b.edges {
		for i, p := range edge {
			p = place(p)
			if i == 0 {
				path.Begin(p, wallHue, roomLight*b.near(p))
				continue
			}
			path.To(p, wallHue, roomLight*b.near(p))
		}
	}
	rest := restLight + (roomUnderNote-restLight)*b.heard
	spots, lit := b.flight.Spots, b.Listener.Level
	if b.flight.Home > 0 { // and on to where it began
		spots = append(spots[:len(spots):len(spots)], spots[0])
	}
	from := place(spots[0])
	for i := 1; i < len(spots); i++ {
		to := place(spots[i])
		hue := 0.02 + 0.8*float64(i-1)/float64(max(len(spots)-2, 1))
		light := rest + noteLight*lit[(i-1)%harmony.Classes]
		path.Begin(from, hue, light*b.near(from))
		path.To(to, hue, light*b.near(to))
		from = to
	}
	path.Rest(place(spots[0]), Extent*0.018, ballHue, 2.2)
}

// Cycle is the ball's path as a sound: across on X, up on Y and toward the
// viewer on Z.
func (b *RoomBall) Cycle() beampath.Cycle {
	b.roll()
	return b.cycle
}
