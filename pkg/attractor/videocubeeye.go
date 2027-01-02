package attractor

import (
	"math"
	"strconv"
	"strings"
)

// VideoCubeEye is where the picture on the faces of the Video Cube is right from: where
// the cube is seen from, or with FACES on held, where it was as the knob came to it.
type VideoCubeEye struct {
	held bool
	turn Turn
}

// Turn is how the solid is seen from there. now is how it is seen, as the channels that
// stand free always are.
func (e *VideoCubeEye) Turn(model string, knob func(id string) float64, now Turn) Turn {
	if model != VideoCubeModel {
		return now
	}
	if knobInt(knob(VideoCubeFaces)) != videoCubeHeld || knobInt(knob(VideoCubeSolid)) >= VideoSolidRow {
		e.held = false
		return now
	}
	if !e.held {
		e.held, e.turn = true, now
	}
	return e.turn
}

// LinkText is what a link says of it: X, Y and Z in degrees, or "" with nothing held.
func (e *VideoCubeEye) LinkText(knob func(id string) float64) string {
	if !e.held || knobInt(knob(VideoCubeFaces)) != videoCubeHeld {
		return ""
	}
	var deg [3]string
	for i, rad := range e.turn.angles() {
		deg[i] = strconv.FormatFloat(math.Round(rad*180/math.Pi*1000)/1000+0, 'f', -1, 64)
	}
	return strings.Join(deg[:], ",")
}

// LinkSet takes that text. Without it, held is from where the cube is seen next.
func (e *VideoCubeEye) LinkSet(text string) {
	*e = VideoCubeEye{}
	parts := strings.Split(text, ",")
	var rad [3]float64
	if len(parts) != len(rad) {
		return
	}
	for i, p := range parts {
		deg, err := strconv.ParseFloat(p, 64)
		if err != nil || math.IsNaN(deg) || math.IsInf(deg, 0) {
			return
		}
		rad[i] = deg * math.Pi / 180
	}
	*e = VideoCubeEye{held: true, turn: TurnOf(rad)}
}
