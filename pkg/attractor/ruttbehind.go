package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/soundraster"
)

// The Rutt-Etra as BEHIND's picture (ruttbehind_js.go and rackhost's ruttbehind.go). It
// has its own knobs, the backdrop's palette (backlayer.go) and a view of its own, and
// nothing of the model in front.

// RuttBehindShown reports whether BEHIND, at behind, shows the Rutt-Etra behind front.
// Behind itself it is not, as the spectrogram and the shader are not.
func RuttBehindShown(behind, front string) bool {
	return behind == modelRuttEtra.Key && front != modelRuttEtra.Key
}

// RuttBehindView is how the lines behind are seen: turned as the Rutt-Etra opens, by
// Pose, about Mid, from Dist.
type RuttBehindView struct {
	Pose [3]float64
	Mid  [3]float64
	Dist float64
}

// ruttBehindNear keeps the brightest point as far off as the near plane is
// (insidePerspective).
const ruttBehindNear = 1 / (1 - 1/RuttBehindEye)

// RuttBehindEye is how many near planes off the eye stands.
const RuttBehindEye = 10.0

// RuttBehindViewOf has lines of a picture aspect wide fill a scene wide times as wide as
// high. The dark of the picture is a sheet that leans away from the eye, and the scene
// sees the most of it that has no edge in sight.
func RuttBehindViewOf(aspect, wide, displace float64, listens bool) RuttBehindView {
	pose, _ := OpeningPose(modelRuttEtra.Key, false)
	turn := TurnOf(pose)
	flat, lean := turn[1][1], -turn[2][1] // how much of its height shows, and is depth
	if aspect <= 0 {
		aspect = 4.0 / 3
	}
	far := aspect / (ViewTan * max(wide, 0.01)) // where it is as wide as the scene
	high := min(2*ViewTan*far/(flat+ViewTan*lean), 2)
	v := RuttBehindView{Pose: pose, Dist: flat * high / (2 * ViewTan)}
	v.Dist = max(v.Dist, ruttBehindNear*flat*displace/(1-ruttBehindNear*ViewTan*lean/flat))

	// Its nearer half is the larger, so the eye looks at a point below its middle.
	below := ViewTan * ViewTan * v.Dist * lean / flat
	v.Mid = turn.Back().Of([3]float64{0, -below, 0})
	v.Mid[2] -= displace / 2
	if listens {
		v.Dist *= soundraster.Size
		for i := range v.Mid {
			v.Mid[i] *= soundraster.Size
		}
	}
	return v
}

// RuttBehindColors are the colors with the backdrop's palette at p and inside in the
// Video bay's picture, or "". The lines' own, where SRC is off, are those the Rutt-Etra
// opens with. within is the palette of the model inside where that is what it colors.
func RuttBehindColors(p LayerPalette, inside string, knob func(id string) float64) (lines LayerPalette, within *LayerPalette) {
	lines = p
	if p.Source == GradientSourceOff {
		opens := ModelColorsNow(modelRuttEtra.Key, true)
		lines.Source, _ = strconv.Atoi(opens.Src) //nolint:errcheck // a number of ours
		lines.Colors, _ = strconv.Atoi(opens.Map) //nolint:errcheck // as above
	}
	if inside != "" && ColorsModel(modelRuttEtra.Key, inside, knob) == inside {
		lines.Source = gradientSourceCamera
		if p.Source != GradientSourceOff && InsideSourced(p.Source, false) {
			within = &p
		}
	}
	return lines, within
}

// Gradient is the palette as a figure is colored by it.
func (p LayerPalette) Gradient() rasterview.Gradient {
	return rasterview.Gradient{
		Source: p.Source, Colors: p.Colors, Base: p.Base, Mid: p.Mid, Top: p.Top, Freq: p.Freq, Shift: p.Shift,
	}
}

// BackLinkParams are the knobs that a link carries for a model that is behind or on the
// one in front: the Rutt-Etra's and the shader's.
func BackLinkParams(behind, skin string) (out []string) {
	m := BackLayerModel(behind, skin)
	if m != modelRuttEtra.Key && m != "shader" {
		return nil
	}
	for _, k := range ModelOf(m).Knobs {
		out = append(out, k.ID)
	}
	return out
}
