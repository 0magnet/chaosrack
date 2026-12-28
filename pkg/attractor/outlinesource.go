package attractor

import (
	"errors"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// Which outline the Keys play, decided the same way on the page and a native
// rack: the frozen one, or the model's own, which is followed as its knobs
// turn.

// OutlineFrozenID, OutlineFreezeID and OutlineShapeID are the frozen outline's
// text, the FREEZE switch, and the selector that has the Keys play one.
const (
	OutlineFrozenID = "syn-outl"
	OutlineFreezeID = "syn-frz"
	OutlineShapeID  = "syn-shape"
)

const (
	outlineTurnMs = 90  // milliseconds between two outlines while a knob turns
	outlineRestMs = 250 // and how long the knobs rest before one nobody hears is looked at
)

// OutlineSource is that outline.
type OutlineSource struct {
	// Cycle is what plays, nil for nothing, and Err why not.
	Cycle *outline.Cycle
	Err   error

	frozen   string // the text Cycle was read from, empty for the model's
	at       string // the model and its knobs Cycle is of
	next     string // those last seen, and since when
	nextAt   float64
	lookedAt float64
}

// OutlineScene is what an outline is taken from.
type OutlineScene struct {
	Model string
	Knob  func(id string) float64 // the model's knobs
	Words string                  // what Fourier Text writes
	// Held is the loop that a flow is held on, or nil for HeldOutlineOf with
	// the constants as pkg/dynamics has them.
	Held func() HeldOutline
	// Frozen is the frozen outline's text, empty to follow the model, and
	// Playing whether the Keys are set to play an outline.
	Frozen  string
	Playing bool
}

// Look brings the source up to s at nowMs, and reports whether Cycle or Err
// changed. While hold is not empty the outline is to be frozen as it: the
// model that had it has given way to one that has none, and it plays on.
func (o *OutlineSource) Look(s OutlineScene, nowMs float64) (changed bool, hold string) {
	if s.Frozen != "" {
		if s.Frozen == o.frozen {
			return false, ""
		}
		o.frozen, o.at, o.next = s.Frozen, "", ""
		o.Cycle, o.Err = outline.Decode(s.Frozen)
		return true, ""
	}
	held := s.held()
	if held.seeking() && o.Cycle != nil && o.frozen == "" {
		return false, "" // the constants just moved: the last outline until there is another
	}
	at := outlineSceneKey(s, held)
	if at != o.next {
		o.next, o.nextAt = at, nowMs
	}
	if at == o.at && o.frozen == "" {
		return false, ""
	}
	if o.at != "" && nowMs >= o.lookedAt { // not the first, nor a clock set back
		if s.Playing && nowMs-o.lookedAt < outlineTurnMs || !s.Playing && nowMs-o.nextAt < outlineRestMs {
			return false, ""
		}
	}
	was, followed := o.Cycle, o.frozen == "" && o.at != "" && !strings.HasPrefix(o.at, s.Model+" ")
	o.frozen, o.at, o.lookedAt = "", at, nowMs
	o.Cycle, o.Err = s.outline(held)
	if o.Cycle == nil && was != nil && followed && s.Playing {
		return true, was.Encode()
	}
	return true, ""
}

// held is the loop the scene's flow is held on, if it is one.
func (s *OutlineScene) held() HeldOutline {
	switch {
	case !dynamics.HoldKnown(s.Model):
		return HeldOutline{}
	case s.Held != nil:
		return s.Held()
	}
	return HeldOutlineOf(s.Model)
}

// outline is the scene's own, a flow being held as held.
func (s *OutlineScene) outline(held HeldOutline) (*outline.Cycle, error) {
	if dynamics.HoldKnown(s.Model) {
		return outlineOfFlow(s.Model, held)
	}
	return ModelOutline(s.Model, s.Knob, s.Words)
}

// outlineSceneKey says which outline s would give.
func outlineSceneKey(s OutlineScene, held HeldOutline) string {
	b := []byte(s.Model + " ")
	for _, k := range ModelOf(s.Model).Knobs {
		b = append(strconv.AppendFloat(b, s.Knob(k.ID), 'g', 6, 64), ' ')
	}
	if s.Model == "scopetext" {
		b = append(b, s.Words...)
	}
	return string(b) + held.key()
}

// Forget drops what was followed, so that the outline of a scene now gone is
// not held for the one that a link opens.
func (o *OutlineSource) Forget() { *o = OutlineSource{} }

// OutlinePress is what a press of FREEZE does.
type OutlinePress struct {
	// Set is the controls to turn, in order.
	Set [][2]string
	// Err is why nothing was frozen.
	Err error
}

// Press is a press of FREEZE on scene s: sounding is the closed figure of the
// sound now, for a model that draws one. Frozen already, a model of its own
// outline lets go, and one that draws the sound takes the new figure, or with
// no sound lets go. silent is a wave layer turned right down.
func (o *OutlineSource) Press(s OutlineScene, sounding func() (*outline.Cycle, error), silent bool) OutlinePress {
	c, err := (*outline.Cycle)(nil), error(nil)
	if OutlineFreezes(s.Model) {
		c, err = sounding()
	} else if s.Frozen == "" {
		c, err = s.outline(s.held())
	}
	if s.Frozen != "" && (c == nil || errors.Is(err, outline.ErrHeardSilent)) {
		return OutlinePress{Set: [][2]string{{OutlineFrozenID, ""}}}
	}
	if err != nil {
		return OutlinePress{Err: err}
	}
	code := c.Encode()
	if code == "" {
		return OutlinePress{Err: errOutlineCurve}
	}
	p := OutlinePress{Set: [][2]string{{OutlineFrozenID, code}}}
	if silent {
		// Nothing of the wave is up: the instrument that is only the outline.
		return OutlinePress{Set: append(p.Set, [2]string{"syn-preset", keysynth.ShapeOutline})}
	}
	p.Set = append(p.Set, [2]string{OutlineShapeID, keysynth.ShapeOutline})
	return p
}
