package attractor

import "github.com/0magnet/chaosrack/pkg/videoin"

// The Rutt-Etra model: the camera, or a test picture without one, scanned
// line by line, each line a polyline pushed toward the viewer by how bright
// the picture is under it (videoin.RuttEtra). The page draws it in
// ruttetra_js.go and the native rack in rackhost.

// The Rutt-Etra knobs' IDs.
const (
	RuttLines    = "rutt-lines"
	RuttDisplace = "rutt-disp"
	RuttThresh   = "rutt-thresh"
	RuttContrast = "rutt-contrast"
	RuttColor    = "rutt-color"
)

// RuttColorImage is RuttColor's position that colors each point as the
// picture is colored there; 0 leaves the rack's gradient to color it.
const RuttColorImage = 1

// RuttColorNames label RuttColor's positions.
var RuttColorNames = []string{"grad", "image"}

// RuttEtraOf is the scan the Rutt-Etra knobs ask for, knob giving each
// knob's value.
func RuttEtraOf(knob func(id string) float64) videoin.RuttEtra {
	return videoin.RuttEtra{
		Lines:     int(knob(RuttLines)),
		Displace:  float32(knob(RuttDisplace)),
		Threshold: float32(knob(RuttThresh)),
		Contrast:  float32(knob(RuttContrast)),
	}
}

// RuttEtraFigure is a scanned frame as a figure of lines, each point in the
// picture's color when color is set, and the box it fits in.
func RuttEtraFigure(l *videoin.RuttEtraLines, displace float64, color bool) (Figure, [][3]float64) {
	f := Figure{Kind: FigureLines}
	n := len(l.Vertices) / 3
	f.Points = make([][3]float64, n)
	for i := range n {
		f.Points[i] = [3]float64{float64(l.Vertices[3*i]), float64(l.Vertices[3*i+1]), float64(l.Vertices[3*i+2])}
	}
	f.Edges = append([]uint16(nil), l.Indices...)
	if color {
		f.Colors = append([][3]float32(nil), l.Colors...)
	}
	return f, ruttEtraBox(float64(l.Aspect), displace)
}

// ruttEtraBox is the corners of the box a scan of a picture aspect wide
// fits in, displace deep: the frame stays still as the picture changes.
func ruttEtraBox(aspect, displace float64) [][3]float64 {
	if aspect <= 0 {
		aspect = 4.0 / 3
	}
	z := max(displace/2, 0.05)
	return [][3]float64{{-aspect, -1, -z}, {aspect, 1, z}}
}

// The knobs' starting values.
const (
	ruttLinesDef    = 60
	ruttDispDef     = 0.6
	ruttThreshDef   = 0.05
	ruttContrastDef = 1
)
