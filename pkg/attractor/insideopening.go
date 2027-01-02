package attractor

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// The pose the model inside opens in. Its angles say how it stands, as the View's do for
// the model on the screen, so that it is square to what shows it with them at 0.

// InsideOpening is the angles, in degrees, that model has as it is chosen to be the one
// inside, with its knobs at knob.
func InsideOpening(model string, knob func(id string) float64) (deg [3]float64) {
	if knob == nil {
		knob = InsideKnob(model)
	}
	pose, _ := OpeningPose(model, GridModelFlat(model, knob))
	for i, rad := range pose {
		deg[i] = insideDegrees(rad)
	}
	return deg
}

func insideDegrees(rad float64) float64 {
	return math.Round(math.Remainder(rad*180/math.Pi, 360)*1000) / 1000
}

// InsideOpened is which model the angles were set for, and to what.
type InsideOpened struct {
	Model string
	At    [3]float64
}

// Choose is model put inside with its knobs at knob: to is where the angles go, unless
// they are those of that model already.
func (o *InsideOpened) Choose(model string, knob func(id string) float64) (to [3]float64, set bool) {
	if o.Model == model {
		return to, false
	}
	*o = InsideOpened{model, InsideOpening(model, knob)}
	return o.At, true
}

// Follow has a model that became flat, or is no longer, stand as such a one opens, if
// nobody has turned it from now on. It is asked once a frame.
func (o *InsideOpened) Follow(model string, knob func(id string) float64, now [3]float64) (to [3]float64, set bool) {
	if o.Model != model {
		return to, false
	}
	was := o.At
	o.At = InsideOpening(model, knob)
	return o.At, o.At != was && now == was
}

// LinkInsideOpening is the link key that says the angles of the model inside are those
// it stands at. They were from the pose it opens in when links did not have it.
const LinkInsideOpening = "ivo"

// insideAngleKeys are the link keys of those angles.
var insideAngleKeys = [3]string{"ivx", "ivy", "ivz"}

const insideModelKey = "ivm"

// insideLink is link h with the angles of the model inside, if it has one, as they are
// now and all three said: choosing the model sets them.
func insideLink(h string) string {
	parts := strings.Split(h, "&")
	said, model, angles := false, "", [3]float64{}
	knobs := map[string]float64{}
	kept := parts[:0:0]
	for i, p := range parts {
		k, v, _ := strings.Cut(p, "=")
		at := slices.Index(insideAngleKeys[:], k)
		switch {
		case i > 0 && k == LinkInsideOpening:
			said = true
			continue
		case at >= 0 && at < len(angles):
			angles[at], _ = linkFloat(v)
			continue
		case i > 0 && k == insideModelKey:
			model = v
		case i > 0 && strings.HasPrefix(k, InsideKnobLink):
			if f, ok := linkFloat(v); ok {
				knobs[model+"-"+strings.TrimPrefix(k, InsideKnobLink)] = f
			}
		}
		kept = append(kept, p)
	}
	if model == "" || model == InsideOff {
		return h
	}
	if !said {
		own := InsideKnob(model)
		opens := InsideOpening(model, func(id string) float64 {
			if v, ok := knobs[id]; ok {
				return v
			}
			return own(id)
		})
		if angles == [3]float64{} {
			angles = opens
		} else {
			turned := TurnOf(radiansOf(angles)).After(TurnOf(radiansOf(opens))).angles()
			for i, rad := range turned {
				angles[i] = insideDegrees(rad)
			}
		}
	}
	for i, key := range insideAngleKeys {
		kept = append(kept, key+"="+strconv.FormatFloat(math.Round(angles[i]*1000)/1000, 'f', -1, 64))
	}
	return strings.Join(append(kept, LinkInsideOpening+"=1"), "&")
}

func radiansOf(deg [3]float64) (rad [3]float64) {
	for i, d := range deg {
		rad[i] = d * math.Pi / 180
	}
	return rad
}
