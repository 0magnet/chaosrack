package attractor

import (
	"errors"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// The outline of a flow: the closed loop that its HOLD and LOOP ask for.

// Why a flow that has a HOLD has no loop to play.
var (
	errOutlineFree    = errors.New("its path never closes. Turn HOLD up, and the loop it is held on is played")
	errOutlineLost    = errors.New("no loop was found with its constants as they are")
	errOutlineSeeking = errors.New("its loop is being looked for")
)

// outlineLoopPlaces is how many places round a loop its harmonics are worked
// out from.
const outlineLoopPlaces = 1024

// HeldOutline is the loop a flow is held on, or why there is none.
type HeldOutline struct {
	loop  *dynamics.Loop
	state dynamics.HoldState
}

// HeldOutlineOf is flow mode's, at its knobs and constants as pkg/dynamics has
// them now. One that is no flow has none.
func HeldOutlineOf(mode string) (h HeldOutline) {
	if dynamics.HoldKnown(mode) {
		h.loop, h.state = dynamics.LoopHeld(mode)
	}
	return h
}

// seeking reports whether the loop is still being looked for.
func (h HeldOutline) seeking() bool { return h.loop == nil && h.state == dynamics.HoldSeeking }

// key says which loop it is.
func (h HeldOutline) key() string {
	b := strconv.AppendInt(nil, int64(h.state), 10)
	if h.loop != nil {
		b = strconv.AppendFloat(append(b, ' '), h.loop.Period, 'g', 9, 64)
		for _, x := range h.loop.At(0) {
			b = strconv.AppendFloat(append(b, ' '), x, 'g', 9, 64)
		}
	}
	return string(b)
}

// cycle is the loop as an outline. The note is the whole trip, so the sound
// repeats at the pitch of the key however often the loop goes round.
func (h HeldOutline) cycle() (*outline.Cycle, error) {
	switch {
	case h.loop != nil:
	case h.state == dynamics.HoldLost:
		return nil, errOutlineLost
	case h.state == dynamics.HoldSeeking:
		return nil, errOutlineSeeking
	default:
		return nil, errOutlineFree
	}
	places := make([]outline.Point, outlineLoopPlaces)
	for i := range places {
		p := h.loop.At(h.loop.Period * float64(i) / outlineLoopPlaces)
		places[i] = outline.Point{p[0], p[1], p[2]}
	}
	return outline.CycleSampled(places), nil
}

// outlineOfFlow is flow mode's outline, held as h.
func outlineOfFlow(mode string, h HeldOutline) (*outline.Cycle, error) {
	if why := dynamics.HoldRefusal(mode); why != "" {
		return nil, errors.New(why)
	}
	if !dynamics.HoldKnown(mode) {
		return nil, errOutlineFlow
	}
	return h.cycle()
}
