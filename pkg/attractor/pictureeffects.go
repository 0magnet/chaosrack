package attractor

import (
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
	videochain.FeedbackUp: "vfx-fbk-up", videochain.FeedbackFocus: "vfx-fbk-foc", videochain.FeedbackNegative: "vfx-fbk-neg",
	videochain.TrailsOn: "vfx-trl-on", videochain.TrailsTime: "vfx-trl-time", videochain.TrailsHue: "vfx-trl-hue",
	videochain.MagnetStrength: MagnetStrength, videochain.MagnetX: MagnetX, videochain.MagnetY: MagnetY,
	videochain.MagnetDistance: magnetDistance, videochain.MagnetTilt: magnetTilt, videochain.MagnetTurn: magnetTurn,
	videochain.LevelsInvert: LevelsInvert, videochain.LevelsBright: levelsBright, videochain.LevelsContrast: levelsContrast,
	videochain.LevelsGamma: levelsGamma, videochain.LevelsSteps: levelsSteps, videochain.LevelsColor: levelsColor,
}

// pictureModules are the modules the effects' knobs are on.
var pictureModules = []*RackModule{&modulePicture, &moduleFeedback, &moduleMagnet, &moduleLevels}

// pictureControl is knob id of the effects, or nil.
func pictureControl(id string) *ControlDesc {
	for _, m := range pictureModules {
		if d := m.control(id); d != nil {
			return d
		}
	}
	return nil
}

// PictureEffectsFrom are the effects as the rack has them: value is a control's
// value, as far as it has the control.
func PictureEffectsFrom(value func(id string) (float64, bool)) (s videochain.Settings) {
	for k, id := range pictureControls {
		if v, ok := value(id); ok {
			if d := pictureControl(id); d != nil {
				v = max(v, d.Lowest())
			}
			s.Knobs[k] = v
		} else {
			s.Knobs[k] = pictureDefault(id)
		}
	}
	return s
}

// pictureDefault is where control id stands as the rack opens, 0 for a switch.
func pictureDefault(id string) float64 {
	if d := pictureControl(id); d != nil {
		return d.resting()
	}
	return 0
}

// pictureRoutes are the knobs that a route can turn of the effects that have a switch.
func pictureRoutes() (out []EffectRoutes) {
	for k, id := range pictureControls {
		if videochain.KnobSwitch(k) {
			out = append(out, EffectRoutes{Switch: id})
		} else if d := pictureControl(id); d != nil && moduleMagnet.control(id) == nil && moduleLevels.control(id) == nil {
			last := &out[len(out)-1]
			last.Knobs = append(last.Knobs, routedKnob(d))
		}
	}
	return out
}

// routedKnob is an effect's knob d as a route has it: named by the effect first,
// and with none of its range where the effect is off.
func routedKnob(d *ControlDesc) ModelKnob {
	return modelKnob(d.ID, strings.Split(d.ID, "-")[1]+" "+d.routeLabel(), float32(d.resting()), float32(d.Lowest()), float32(d.Max), float32(d.Step))
}
