package attractor

import "github.com/0magnet/chaosrack/pkg/colormap"

// ColorCellPhosphor are the cells of the Colors module that a phosphor takes the color of.
var ColorCellPhosphor = []string{"gradient-source", "gradient-colors", "color-base", "color-mid", "color-top"}

// ColorCellUsed reports whether the cell of control id of the Colors module, a swatch by
// its color's id, does something to model with SRC at src and MAP at colors. One that does
// not stays on the panel, dark.
func ColorCellUsed(id, model string, src, colors int) bool {
	off, sourced := src == GradientSourceOff, modeUsesGradientSource(model)
	switch id {
	case "gradient-source":
		// The analyzers are each built from one quantity, which SRC does not change.
		return sourced
	case "gradient-colors":
		// A trace that follows nothing has no value to map.
		return !sourced || !off
	case "color-base":
		return off || colors != 4 // a hue sweep has no fixed colors
	case "color-mid":
		return !off && colors == 3
	case "color-top":
		return !off && (colors == 2 || colors == 3)
	case "rainbow-freq":
		// The width of the window on a map: the hue sweep and the colormaps have one.
		return colors == 4 || colors >= colormap.First || SourceWraps(src)
	case "palette-shift":
		return !off
	}
	return true
}
