package attractor

import (
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/videochain"
)

// The effects of pkg/videochain on the camera's picture, wherever it is from:
// their controls' ids, and what a route of the Mod matrix can turn of them.

// PictureEffectControls begins the ids of the effects' controls.
const PictureEffectControls = "vfx-"

// pictureControls are the chain's knobs and switches by their ids.
var pictureControls = [videochain.KnobCount]string{
	videochain.MirrorOn: "vfx-mir-on", videochain.MirrorFold: "vfx-mir-fold", videochain.MirrorAngle: "vfx-mir-angl",
	videochain.KeyOn: "vfx-key-on", videochain.KeyHue: "vfx-key-hue", videochain.KeyWide: "vfx-key-wide",
	videochain.ColorOn: "vfx-col-on", videochain.ColorHue: "vfx-col-hue", videochain.ColorSplit: "vfx-col-splt",
	videochain.EdgesOn: "vfx-edg-on", videochain.EdgesGain: "vfx-edg-gain", videochain.EdgesMix: "vfx-edg-mix",
	videochain.FeedbackOn: "vfx-fbk-on", videochain.FeedbackGain: "vfx-fbk-gain", videochain.FeedbackHue: "vfx-fbk-hue",
	videochain.FeedbackZoom: "vfx-fbk-zoom", videochain.FeedbackTurn: "vfx-fbk-turn", videochain.FeedbackSide: "vfx-fbk-side",
	videochain.TrailsOn: "vfx-trl-on", videochain.TrailsTime: "vfx-trl-time", videochain.TrailsHue: "vfx-trl-hue",
}

var pictureModules = []*RackModule{&modulePicture, &moduleFeedback}

// PictureEffectsFrom are the effects as the rack has them: value is a control's
// value, as far as it has the control.
func PictureEffectsFrom(value func(id string) (float64, bool)) (s videochain.Settings) {
	for k, id := range pictureControls {
		if v, ok := value(id); ok {
			s.Knobs[k] = v
		} else {
			s.Knobs[k] = pictureDefault(id)
		}
	}
	return s
}

// pictureDefault is where control id stands as the rack opens, 0 for a switch.
func pictureDefault(id string) float64 {
	for _, m := range pictureModules {
		if d := m.control(id); d != nil {
			return d.Def
		}
	}
	return 0
}

// pictureRoutes are the effects' knobs that a route can turn, all of them.
func pictureRoutes() (out []EffectRoutes) {
	for k, id := range pictureControls {
		if videochain.KnobSwitch(k) {
			out = append(out, EffectRoutes{Switch: id})
			continue
		}
		for _, m := range pictureModules {
			if d := m.control(id); d != nil {
				last := &out[len(out)-1]
				last.Knobs = append(last.Knobs, routedKnob(d))
			}
		}
	}
	return out
}

// routedKnob is an effect's knob d as a route has it: named by the effect first.
func routedKnob(d *ControlDesc) ModelKnob {
	return modelKnob(d.ID, strings.Split(d.ID, "-")[1]+" "+d.Label, float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step))
}

// pictureKnob is control id's place in the effects' settings, or -1.
func pictureKnob(id string) int { return slices.Index(pictureControls[:], id) }
