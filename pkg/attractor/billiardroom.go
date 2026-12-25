package attractor

import (
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/billiard"
)

var modelBilliardRoom = mathModel("billiard3", "Billiard Room", soundFigureOf(newBilliardRoom), modelColors(3, 8), ModelOpening{Pose: [3]float64{10, 350, 0}, Links: true},
	modelDial("billiard3-room", "room", float32(billiard.RoomEllipsoid), billiard.RoomNames, []string{"ellip", "box", "tetra", "caps"}),
	modelKnob("billiard3-bend", "shape", 0.09, 0, 1, 0.01),
	modelKnob("billiard3-start", "start", 0.8, 0, 1, 0.005),
	modelKnob("billiard3-turn", "turn", 38, 0, 360, 0.5),
	modelKnob("billiard3-tilt", "tilt", -63, -90, 90, 0.5),
	modelKnob("billiard3-bounces", "bounce", 300, 1, billiard.RoomBouncesMax, 1),
).reads("home")

// billiardRoom is the Billiard Room (pkg/billiard) at a panel's knobs.
type billiardRoom struct {
	*billiard.RoomBall
	*beamOnly
}

func newBilliardRoom() billiardRoom { return billiardRoom{billiard.NewRoomBall(), &beamOnly{}} }

func (b billiardRoom) Set(id string, v float32) bool {
	switch id {
	case "billiard3-room":
		b.Room = billiard.Room(knobInt(float64(v)))
	case "billiard3-bend":
		b.Bend = knobSteps(v)
	case "billiard3-start":
		b.Start = knobSteps(v)
	case "billiard3-turn":
		b.Turn = knobSteps(v)
	case "billiard3-tilt":
		b.Tilt = knobSteps(v)
	case "billiard3-bounces":
		b.Bounces = knobInt(float64(v))
	default:
		return false
	}
	return true
}

func (b billiardRoom) Hear(signals [4][]float32, rate int) {
	b.RoomBall.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (b billiardRoom) FigureNext(dt float64) Figure { return b.figureNext(b, dt) }

// SeenFrom is the side it is seen from, for the far side to be darker.
func (b billiardRoom) SeenFrom(v beampath.View) { b.View = v }
