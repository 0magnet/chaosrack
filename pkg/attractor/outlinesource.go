package attractor

import (
	"cmp"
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

// OutlineFrozenID is the frozen outlines' text (outline.CodeJoin),
// OutlineFreezeID the FREEZE switch, OutlineFreezeToID the one for what MORPH
// goes to, and OutlineShapeID the selector that has the Keys play an outline.
const (
	OutlineFrozenID   = "syn-outl"
	OutlineFreezeID   = "syn-frz"
	OutlineFreezeToID = "syn-frzb"
	OutlineShapeID    = "syn-shape"
)

// OutlineFreezeSwitch is whether the control id is one of the two switches.
func OutlineFreezeSwitch(id string) bool { return id == OutlineFreezeID || id == OutlineFreezeToID }

const (
	outlineTurnMs = 90  // milliseconds between two outlines while a knob turns
	outlineRestMs = 250 // and how long the knobs rest before one nobody hears is looked at
)

// OutlineSource is that outline, and the one MORPH goes to: the second frozen
// one, or with only the first frozen the model's own.
type OutlineSource struct {
	outlineEnd
	to    outlineEnd
	near  *outline.Cycle // to's, lined up with the first
	first *outline.Cycle // which that was
	owed  bool           // a change is still to be reported
}

// Ends are the outline at MORPH 0 and the one at 1, nil for none. With only
// the second to have, it is played wherever MORPH is.
func (o *OutlineSource) Ends() (from, to *outline.Cycle) {
	if o.Cycle == nil {
		return o.to.Cycle, nil
	}
	return o.Cycle, o.near
}

// outlineEnd is one of the two outlines.
type outlineEnd struct {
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
	// Frozen is the frozen outlines' text, empty to follow the model, and
	// Playing whether the Keys are set to play an outline.
	Frozen  string
	Playing bool
	// Morphing is whether the first outline alone is not enough.
	Morphing bool
}

// Look brings the source up to s at nowMs, and reports whether Ends or Err
// changed. While hold is not empty the outlines are to be frozen as it: the
// model that had one has given way to one that has none, and it plays on.
func (o *OutlineSource) Look(s OutlineScene, nowMs float64) (changed bool, hold string) {
	from, to := outline.CodeSplit(s.Frozen)
	s.Frozen = from
	changed, hold = o.look(s, nowMs)
	toChanged, toHold := false, ""
	if to != "" || from != "" && s.Morphing {
		s.Frozen = to
		toChanged, toHold = o.to.look(s, nowMs)
	} else if o.to != (outlineEnd{}) {
		o.to, toChanged = outlineEnd{}, true
	}
	if toChanged || o.first != o.Cycle {
		o.near, o.first = nil, o.Cycle
		if o.Cycle != nil && o.to.Cycle != nil {
			o.near = o.to.Cycle.Toward(o.Cycle)
		}
	}
	if hold != "" || toHold != "" {
		hold = outline.CodeJoin(cmp.Or(hold, from), cmp.Or(toHold, to))
	}
	changed = changed || toChanged || o.owed
	o.owed = changed && hold != ""
	return changed, hold
}

// look is Look for one end, whose own text s has.
func (o *outlineEnd) look(s OutlineScene, nowMs float64) (changed bool, hold string) {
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

// Press is a press of the FREEZE switch id on scene s: sounding is the closed
// figure of the sound now, for a model that draws one. Frozen already, a model
// of its own outline lets go, and one that draws the sound takes the new
// figure, or with no sound lets go. silent is a wave layer turned right down.
func (o *OutlineSource) Press(id string, s OutlineScene, sounding func() (*outline.Cycle, error), silent bool) OutlinePress {
	from, to := outline.CodeSplit(s.Frozen)
	mine := &from
	if id == OutlineFreezeToID {
		mine = &to
	}
	c, err := (*outline.Cycle)(nil), error(nil)
	if OutlineFreezes(s.Model) {
		c, err = sounding()
	} else if *mine == "" {
		c, err = s.outline(s.held())
	}
	if *mine != "" && (c == nil || errors.Is(err, outline.ErrHeardSilent)) {
		*mine = ""
		return OutlinePress{Set: [][2]string{{OutlineFrozenID, outline.CodeJoin(from, to)}}}
	}
	if err != nil {
		return OutlinePress{Err: err}
	}
	code := c.Encode()
	if code == "" {
		return OutlinePress{Err: errOutlineCurve}
	}
	*mine = code
	p := OutlinePress{Set: [][2]string{{OutlineFrozenID, outline.CodeJoin(from, to)}}}
	if silent {
		// Nothing of the wave is up: the instrument that is only the outline.
		return OutlinePress{Set: append(p.Set, [2]string{"syn-preset", keysynth.ShapeOutline})}
	}
	p.Set = append(p.Set, [2]string{OutlineShapeID, keysynth.ShapeOutline})
	return p
}
