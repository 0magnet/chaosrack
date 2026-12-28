package attractor

import (
	"github.com/0magnet/chaosrack/pkg/ntsc"
)

// The Broadcast: the Video bay's picture sent and received as NTSC television
// (pkg/ntsc) before the Picture module's effects have it. A column for the air, one for
// what the receiver holds on to, and one for its colors.

// BroadcastControls begins the ids of its controls.
const BroadcastControls = "air-"

// The module's controls.
const (
	broadcastSnow       = "air-snow"
	broadcastGhost      = "air-ghost"
	broadcastDelay      = "air-delay"
	broadcastCutoff     = "air-cutoff"
	broadcastHorizontal = "air-hhold"
	broadcastVertical   = "air-vhold"
	BroadcastDecoder    = "air-decoder"
	broadcastTint       = "air-tint"
	broadcastColor      = "air-color"
)

// The positions of DECODER that are not the first.
const (
	broadcastNotch = "notch"
	broadcastComb  = "comb"
)

var moduleBroadcast = RackModule{
	Title: "Broadcast", Section: secVideo, Page: "play", InAudioRack: true, ID: "broadcast-module", Doc: "broadcast", Standard: true,
	Cells: []ControlDesc{
		{ID: broadcastSnow, Label: "snow", Max: ntsc.SnowMost, Step: 1, PermaKey: "bsn"},
		{ID: broadcastGhost, Label: "ghost", Min: -ntsc.GhostMost, Max: ntsc.GhostMost, Step: 0.01, Signed: true, PermaKey: "bgh"},
		{ID: broadcastDelay, Label: "delay", Min: ntsc.DelayLeast, Max: ntsc.DelayMost, Step: 0.1, Def: ntsc.Rest().Delay, PermaKey: "bdl"},

		{ID: broadcastCutoff, Label: "cutoff", Min: ntsc.CutoffLeast, Max: ntsc.CutoffMost, Step: 0.1, Def: ntsc.CutoffMost, PermaKey: "bct"},
		{ID: broadcastHorizontal, Label: "h hold", Min: -ntsc.HorizontalHoldMost, Max: ntsc.HorizontalHoldMost, Step: 10, Signed: true, PermaKey: "bhh"},
		{ID: broadcastVertical, Label: "v hold", Min: -ntsc.VerticalHoldMost, Max: ntsc.VerticalHoldMost, Step: 0.1, Signed: true, PermaKey: "bvh"},

		{ID: BroadcastDecoder, Label: "decoder", IsSelect: true, SelectDef: "auto", PermaKey: "bdc", Options: []ControlOption{
			{Value: "auto", Text: "auto"}, {Value: broadcastNotch, Text: "notch"}, {Value: broadcastComb, Text: "comb"},
		}},
		{ID: broadcastTint, Label: "tint", Min: -180, Max: 180, Step: 1, Signed: true, PermaKey: "btn"},
		{ID: broadcastColor, Label: "color", Max: ntsc.ColorMost, Step: 0.01, Def: 1, PermaKey: "bcl"},
	},
}

// broadcastRouting are its knobs that a route of the Mod matrix can turn. They have rows
// there while the broadcast is on.
var broadcastRouting = func() EffectRoutes {
	out := EffectRoutes{Switch: BroadcastDecoder, On: broadcastNotch}
	for d := range moduleBroadcast.Controls {
		if d.ID != broadcastDelay { // no fault by itself
			out.Rests = append(out.Rests, d)
		}
	}
	for _, k := range [][2]string{
		{broadcastSnow, "air snow"}, {broadcastGhost, "air ghst"}, {broadcastDelay, "air dely"}, {broadcastCutoff, "air cut"},
		{broadcastHorizontal, "air hhld"}, {broadcastVertical, "air vhld"}, {broadcastTint, "air tint"}, {broadcastColor, "air colr"},
	} {
		d := moduleBroadcast.control(k[0])
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// BroadcastSettingsFrom is the broadcast as the rack has it, by a knob's number and
// DECODER's position.
func BroadcastSettingsFrom(number func(id string) float64, decoder string) ntsc.Settings {
	s := ntsc.Settings{
		Snow: number(broadcastSnow), Ghost: number(broadcastGhost), Delay: number(broadcastDelay), Cutoff: number(broadcastCutoff),
		HorizontalHold: number(broadcastHorizontal), VerticalHold: number(broadcastVertical),
		Tint: number(broadcastTint), Color: number(broadcastColor),
	}
	switch decoder {
	case broadcastNotch:
		s.Decoder = ntsc.DecodeTrap
	case broadcastComb:
		s.Decoder = ntsc.DecodeComb
	}
	return s
}

// BroadcastUp reports whether the picture is broadcast, by where the controls stand,
// whatever a route does to them: one that comes by the rest does not stop it.
func BroadcastUp(value func(id string) string) bool { return broadcastRouting.UpWith(value) }
