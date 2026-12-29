package attractor

import "math"

// The Magnet: a bar magnet at the tube of the Video bay's monitor (pkg/tubemagnet), the
// last of what is done to its picture, so that all that shows the picture has it bent.

// The module's controls.
const (
	MagnetStrength = "vfx-mag-str"
	MagnetX        = "vfx-mag-x"
	MagnetY        = "vfx-mag-y"
	magnetDistance = "vfx-mag-dist"
	magnetTilt     = "vfx-mag-tilt"
	magnetTurn     = "vfx-mag-turn"
)

var moduleMagnet = RackModule{
	Title: "Magnet", Section: secInside, Page: "play", InAudioRack: true, ID: "magnet-module", Doc: "magnet", Standard: true,
	Cells: []ControlDesc{
		{ID: MagnetStrength, Label: "strength", Min: -100, Max: 100, Step: 1, Signed: true, PermaKey: "xgs"},
		{ID: magnetDistance, Label: "distance", Min: 5, Max: 150, Step: 1, Def: 30, PermaKey: "xgd"},
		{ID: magnetTilt, Label: "tilt", Max: 90, Step: 1, PermaKey: "xgt"},

		{ID: MagnetX, Label: "x", Min: -150, Max: 150, Step: 1, Signed: true, PermaKey: "xgx"},
		{ID: MagnetY, Label: "y", Min: -150, Max: 150, Step: 1, Signed: true, PermaKey: "xgy"},
		{ID: magnetTurn, Label: "turn", Min: -180, Max: 180, Step: 1, Signed: true, PermaKey: "xgr"},
	},
}

// magnetRouting are its knobs that a route of the Mod matrix can turn. They have rows
// there while it has any strength.
var magnetRouting = func() EffectRoutes {
	out := EffectRoutes{Rests: []*ControlDesc{moduleMagnet.control(MagnetStrength)}}
	for _, k := range [][2]string{
		{MagnetStrength, "mag str"}, {magnetDistance, "mag dist"}, {magnetTilt, "mag tilt"},
		{MagnetX, "mag x"}, {MagnetY, "mag y"}, {magnetTurn, "mag turn"},
	} {
		d := moduleMagnet.control(k[0])
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// MagnetHand is where X and Y stand for a hand at a place on the monitor, x and y in a
// screen of screenWide by screenHigh that fits a picture of wide by high, and whether it
// is on the picture.
func MagnetHand(x, y, screenWide, screenHigh, wide, high float64) (at [2]float64, on bool) {
	k := min(screenWide/max(wide, 1), screenHigh/max(high, 1)) / 2
	of := func(from, half float64, id string) float64 {
		d := moduleMagnet.control(id)
		return min(max(math.Round(100*from/max(half, 1)), d.Min), d.Max)
	}
	at = [2]float64{of(x-screenWide/2, k*wide, MagnetX), of(screenHigh/2-y, k*high, MagnetY)}
	return at, math.Abs(at[0]) <= 100 && math.Abs(at[1]) <= 100
}
