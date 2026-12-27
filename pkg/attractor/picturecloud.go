package attractor

import (
	"errors"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/videoin"
	"github.com/0magnet/chaosrack/pkg/videoscope"
)

// The Color Cloud and the Waveform 3-D: the two Video scopes with a depth, as points in
// the picture's own colors (videoscope.Cloud). The page draws them in picturecloud_js.go
// and the native rack in rackhost. With nothing on they are of the test picture.

// The two models' knobs.
const (
	ColorCloudGain   = "ccloud-gain"
	ColorCloudWays   = "ccloud-ways"
	ColorCloudCage   = "ccloud-cage"
	ColorCloudMatrix = "ccloud-matrix"
	Waveform3DDepth  = "wave3d-depth"
	Waveform3DMatrix = "wave3d-matrix"
)

var pictureMatrixNames = []string{"sd", "hd"}

var modelColorCloud = Model{
	Key: "colorcloud", Label: "Color Cloud", Class: ClassGeometry, Opens: ModelOpening{Pose: [3]float64{18, 30, 0}, Still: true}, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelKnob(ColorCloudGain, "gain", 1, 0.5, videoscope.GainMost, 0.05),
		modelKnob(ColorCloudWays, "ways", 0.5, 0, 1, 0.01),
		modelDial(ColorCloudCage, "cage", 1, []string{"off", "on"}, nil),
		modelDial(ColorCloudMatrix, "matrix", 0, pictureMatrixNames, nil),
	},
}

var modelWaveform3D = Model{
	Key: "waveform3d", Label: "Waveform 3-D", Class: ClassGeometry, Opens: ModelOpening{Pose: [3]float64{22, 32, 0}, Still: true}, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelDial(Waveform3DDepth, "depth", 0, []string{"lines", "rgb", "time"}, nil),
		modelDial(Waveform3DMatrix, "matrix", 0, pictureMatrixNames, nil),
	},
}

// PictureClouded reports whether model is one of the two, whose points have colors of
// their own.
func PictureClouded(model string) bool {
	return model == modelColorCloud.Key || model == modelWaveform3D.Key
}

// PictureCloud is one of the two as it runs.
type PictureCloud struct {
	model string
	knobs map[string]float32
	cloud videoscope.Cloud

	of     *videoin.Frame // what the cloud was last made of, and how
	seq    uint64
	made   videoscope.Settings
	ways   float64
	shape  videoscope.Shape
	waited float64 // the seconds since

	cage, cageColors [][3]float32
	cageFor          videoscope.Settings
}

// NewPictureCloud is model with its knobs as the rack opens.
func NewPictureCloud(model string) *PictureCloud {
	c := &PictureCloud{model: model, knobs: map[string]float32{}}
	for _, k := range ModelOf(model).Knobs {
		c.knobs[k.ID] = k.Def
	}
	return c
}

// Set turns knob id to v.
func (c *PictureCloud) Set(id string, v float32) { c.knobs[id] = v }

func (c *PictureCloud) settings() (s videoscope.Settings) {
	s.HD = c.knobs[ColorCloudMatrix] > 0.5 || c.knobs[Waveform3DMatrix] > 0.5
	s.Gain = float64(c.knobs[ColorCloudGain])
	return s
}

// timeStep is how often DEPTH's time goes on by itself, in seconds.
const timeStep = 0.1

// Take has the cloud be of picture f, seconds after the last, and reports whether it is
// another cloud for it.
func (c *PictureCloud) Take(f *videoin.Frame, seconds float64) bool {
	s, ways, shape := c.settings(), float64(c.knobs[ColorCloudWays]), videoscope.Shape(knobInt(float64(c.knobs[Waveform3DDepth])))
	c.waited += seconds
	if f != nil && c.of == f && c.seq == f.Seq && c.made == s && c.ways == ways && c.shape == shape && (shape != videoscope.ShapeTime || c.waited < timeStep) {
		return false
	}
	if c.model == modelWaveform3D.Key {
		c.cloud.ReadWaveform(f, s, shape, c.waited)
	} else {
		c.cloud.ReadColors(f, s, ways)
	}
	c.waited, c.made, c.ways, c.shape = 0, s, ways, shape
	if c.of = f; f != nil {
		c.seq = f.Seq
	}
	return true
}

// cageDots is how many dots an edge of the cage has, and cageLight how bright they are.
const (
	cageDots  = 48
	cageLight = 0.55
)

// cageSet makes the cage of all the colors there are as dots, each in its color but for
// black, which would not be seen.
func (c *PictureCloud) cageSet() {
	s := c.settings()
	if c.cage != nil && c.cageFor == s {
		return
	}
	c.cageFor, c.cage, c.cageColors = s, c.cage[:0], c.cageColors[:0]
	m, edges := s.Matrix(), []float32(nil)
	edges = m.Cage(s.Gain)
	for ; len(edges) >= 6; edges = edges[6:] {
		for i := range cageDots {
			t := (float32(i) + 0.5) / cageDots
			var p, color [3]float32
			for a := range p {
				p[a] = edges[a] + t*(edges[3+a]-edges[a])
			}
			r, g, b := m.ColorAt(float64(p[0]), float64(p[1]), float64(p[2]), s.Gain)
			for a, v := range [3]float64{r, g, b} {
				color[a] = cageLight * float32(min(max(0.25+0.75*v, 0), 1))
			}
			c.cage, c.cageColors = append(c.cage, p), append(c.cageColors, color)
		}
	}
}

// cageEach gives put every dot of the cage while it is on.
func (c *PictureCloud) cageEach(put func(p, color [3]float32)) {
	if c.model != modelColorCloud.Key || c.knobs[ColorCloudCage] < 0.5 {
		return
	}
	c.cageSet()
	for i, p := range c.cage {
		put(p, c.cageColors[i])
	}
}

// Vertices are the points for the trace's program with linedraw.OwnColorSource, in dst.
func (c *PictureCloud) Vertices(dst []float32) []float32 {
	dst = dst[:0]
	points := c.cloud.Points
	for i, color := range c.cloud.Colors {
		light := 255 * c.cloud.Lights[i]
		red, green, blue := uint32(color[0]*light+0.5), uint32(color[1]*light+0.5), uint32(color[2]*light+0.5)
		dst = append(dst, points[3*i], points[3*i+1], points[3*i+2], float32(red<<16|green<<8|blue))
	}
	c.cageEach(func(p, color [3]float32) { dst = append(dst, p[0], p[1], p[2], colorPacked(color)) })
	return dst
}

// colorPacked is a color as one number, which linedraw.OwnColorSource takes apart.
func colorPacked(color [3]float32) float32 {
	n := 0
	for _, v := range color {
		n = n<<8 | int(min(max(v, 0), 1)*255+0.5)
	}
	return float32(n)
}

// Figure is the points as a figure of its own.
func (c *PictureCloud) Figure() Figure {
	n := len(c.cloud.Colors) + len(c.cage)
	f := Figure{Kind: FigurePoints, Points: make([][3]float64, 0, n), Colors: make([][3]float32, 0, n)}
	put := func(p, color [3]float32) {
		f.Points = append(f.Points, [3]float64{float64(p[0]), float64(p[1]), float64(p[2])})
		f.Colors = append(f.Colors, color)
	}
	for i, color := range c.cloud.Colors {
		light := c.cloud.Lights[i]
		put([3]float32(c.cloud.Points[3*i:]), [3]float32{color[0] * light, color[1] * light, color[2] * light})
	}
	c.cageEach(put)
	f.Outline, f.DotSize = PictureCloudOutline(c.model), linedraw.OwnColorDot
	return f
}

// PictureCloudOutline is what the view of model is framed to, nil for any other than
// the two: the cage at a gain of 1, or the box that every waveform fits in. No picture
// and no knob is in it.
func PictureCloudOutline(model string) (out [][3]float64) {
	switch model {
	case modelColorCloud.Key:
		cage := videoscope.SD.Cage(1)
		for ; len(cage) >= 3; cage = cage[3:] {
			out = append(out, [3]float64{float64(cage[0]), float64(cage[1]), float64(cage[2])})
		}
	case modelWaveform3D.Key:
		for i := range 8 {
			side := func(bit int) float64 { return float64(i>>bit&1)*2 - 1 }
			out = append(out, [3]float64{side(0) * videoscope.WaveformHalfWide, side(1), side(2)})
		}
	}
	return out
}

// ErrPictureCloudLoose is why neither is exported for printing.
var ErrPictureCloudLoose = errors.New("loose points make no solid: take a PNG or a GIF")
