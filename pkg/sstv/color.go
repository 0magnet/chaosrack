package sstv

// The colors of the Robot and PD modes, from appendix B of Barber's paper: the
// numbers of ITU-R BT.601, 256 to one.

// studioLuma is a color's brightness, from 16 to 235.
func studioLuma(r, g, b float64) float64 { return 16 + (65.738*r+129.057*g+25.064*b)/256 }

// luma is it from 0 to 255, for a mode without colors.
func luma(r, g, b float64) float64 { return (studioLuma(r, g, b) - 16) * 255 / 219 }

// lessLuma are a color's red and blue less its brightness, around 128.
func lessLuma(r, g, b float64) (red, blue float64) {
	return 128 + (112.439*r-94.154*g-18.285*b)/256, 128 + (-37.945*r-74.494*g+112.439*b)/256
}

// colorOf is the color they came of.
func colorOf(y, red, blue float64) (r, g, b float64) {
	y, red, blue = 298.082*(y-16), red-128, blue-128
	return (y + 408.583*red) / 256, (y - 100.291*blue - 208.12*red) / 256, (y + 516.411*blue) / 256
}

// level is x as a byte.
func level(x float64) byte { return byte(min(max(x, 0), 255) + 0.5) }
