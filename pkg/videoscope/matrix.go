// Package videoscope is a television studio's two scopes, worked out from a
// picture: a waveform monitor, which has the brightness against the place across
// the picture, and a vectorscope, which has the hue as an angle and the saturation
// as the distance from the middle. Each is also a figure in three dimensions, for a
// model.
//
// A frame has been made RGB before it gets here, by a browser or by ffmpeg, with
// black at 0 and white at 255, so the scopes make the television signal of it again
// (Matrix). What a file had below black or above white is cut off by then, and is
// on no scope here.
package videoscope

import "math"

// Matrix is how R'G'B' becomes a brightness and two numbers of the color beside it.
// The gamma is the picture's own: a studio's scope is not of linear light either.
type Matrix struct {
	red, green, blue float64 // of the brightness
	u, v             float64 // of blue and red less the brightness
}

// The two matrices. SD is that of the rack's own brightness, chroma key and hue
// (pkg/videochain), so turning a picture's hue turns the vectorscope by that angle.
var (
	// SD has ITU-R BT.601-7 section 2.5.1's brightness, and U and V as composite video
	// had them, with I and Q 33 degrees off their axes.
	SD = Matrix{0.299, 0.587, 0.114, 0.492, 0.877}
	// HD is ITU-R BT.709-6 items 3.2 and 3.3, with CB and CR.
	HD = Matrix{0.2126, 0.7152, 0.0722, 1 / 1.8556, 1 / 1.5748}
)

// YUV is the signal of a color, whose parts are 0 to 1.
func (m *Matrix) YUV(r, g, b float64) (y, u, v float64) {
	y = m.red*r + m.green*g + m.blue*b
	return y, m.u * (b - y), m.v * (r - y)
}

// RGB is the color of a signal, some part of it below 0 or above 1 where no
// screen can show it.
func (m *Matrix) RGB(y, u, v float64) (r, g, b float64) {
	r, b = y+v/m.v, y+u/m.u
	return r, (y - m.red*r - m.blue*b) / m.green, b
}

// axisI and axisQ are NTSC's I and Q axes as colors with no brightness, which any Matrix
// then has a direction for. HD's are those of SMPTE RP 219-1:2014 Tables B.5 and B.7.
var (
	axisI = [3]float64{0.956, -0.272, -1.106}
	axisQ = [3]float64{0.621, -0.647, 1.703}
)

// AxisI is the angle of the I axis on m's vectorscope, counted from U toward V. A
// skin of any shade has its hue close by it.
func (m *Matrix) AxisI() float64 { return m.angle(axisI) }

// AxisQ is the Q axis's.
func (m *Matrix) AxisQ() float64 { return m.angle(axisQ) }

func (m *Matrix) angle(c [3]float64) float64 {
	_, u, v := m.YUV(c[0], c[1], c[2])
	return math.Atan2(v, u)
}
