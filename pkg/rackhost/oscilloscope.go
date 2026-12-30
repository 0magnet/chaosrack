package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/oscilloscope"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Oscilloscope natively (attractor/oscilloscope.go): its beam is a line of the scene,
// and its phosphor the tube that Style's is (crt.go).

// oscilloscopeView is the model's own.
type oscilloscopeView struct {
	signal oscilloscope.Signal
	beam   oscilloscope.Beam
	of     *videoin.Frame // what signal is of, nil when it is of something else
	says   string         // its display
	white  [][3]float32
}

// oscilloscopeHear puts in h what the tube shows in a scene high pixels high and aspect
// times as wide as it is high, if model is the Oscilloscope. Called with r.mu held.
func (r *Rack) oscilloscopeHear(model string, h *heard, look *sceneLook, high int, aspect float64) {
	if model != attractor.OscilloscopeModel {
		return
	}
	look.dots, look.beads = false, 0
	o := &r.analyzers.oscilloscope
	tube := attractor.OscilloscopeTube(r.number, r.pictureSettings())
	r.oscilloscopeAim()
	tube.Apart = attractor.OscilloscopeApart(o.of, aspect)
	wide, light := tube.Spot(high)
	tube.Intensity *= light
	h.spot, h.fit = wide, axes(1)
	h.fig = signalFigure(attractor.FigurePath, o.beam.Land(&tube, o.signal))
	for len(o.white) < len(h.fig.Points) {
		o.white = append(o.white, [3]float32{1, 1, 1})
	}
	h.fig.Colors = o.white[:len(h.fig.Points)]

	lines := tube.Lines()
	h.grat = signalFigure(attractor.FigureLines, lines)
	for i := range lines {
		h.grat.Edges = append(h.grat.Edges, uint16(i)) //nolint:gosec // a graticule has some hundred lines
	}
}

func signalFigure(kind attractor.FigureKind, s oscilloscope.Signal) attractor.Figure {
	f := attractor.Figure{Kind: kind, Points: make([][3]float64, len(s)), Lights: make([]float32, len(s))}
	for i, p := range s {
		f.Points[i], f.Lights[i] = [3]float64{float64(p.X), float64(p.Y)}, p.Light
	}
	return f
}

// oscilloscopeAim has the signal be what INPUT asks for. Called with r.mu held.
func (r *Rack) oscilloscopeAim() {
	o, instead := &r.analyzers.oscilloscope, ""
	switch attractor.OscilloscopeInputNow(r.number) {
	case attractor.OscilloscopeSound:
		fig, _, _ := r.audioFigure(attractor.OscilloscopeModel)
		o.signal, o.of, o.says = o.signal[:0], nil, attractor.OscilloscopeSaysSound
		if fig.Kind == attractor.FigurePoints && len(fig.Points) == 1 { // the beam at rest
			o.signal = o.signal.Dot(0, 0, 1)
			return
		}
		for _, p := range fig.Points {
			o.signal = append(o.signal, oscilloscope.Place{X: float32(p[0]), Y: float32(p[1]), Light: 1})
		}
		return
	case attractor.OscilloscopeInside:
		n := &r.videoIn.inside
		switch {
		case !n.on:
			instead = attractor.OscilloscopeSaysNoModel
		case n.shown != nil && !n.lined:
			instead = attractor.OscilloscopeSaysNoLine
		default:
			o.signal, o.of, o.says = append(o.signal[:0], n.line...), nil, attractor.OscilloscopeSaysLine
			return
		}
	}
	f := r.camStraight()
	o.says = attractor.OscilloscopePictureSays(f != nil, instead)
	if f == nil {
		f = r.camPicture()
	} else if f == o.of {
		return
	}
	o.of, o.signal = f, o.signal[:0].Raster(f)
}

// oscilloscopeInside reports whether the model inside steers its beam. Called with r.mu
// held.
func (r *Rack) oscilloscopeInside() bool {
	return r.model() == attractor.OscilloscopeModel && attractor.OscilloscopeInputNow(r.number) == attractor.OscilloscopeInside
}

// camStraight is camFrame as it is before the magnet, or nil. Called with r.mu held.
func (r *Rack) camStraight() *videoin.Frame {
	f := r.camFrame()
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	b := &c.picture
	if f == nil || f != b.shown || !b.as.Magnetized() {
		return f
	}
	if b.straight == nil || b.straight.Seq != f.Seq {
		b.straight = &videoin.Frame{W: f.W, H: f.H, Seq: f.Seq, Holes: f.Holes, Pix: b.chain.Straight()}
	}
	return b.straight
}

// tubePhosphor is the phosphor the scene is drawn on, and whether it is on one. Called with
// r.mu held.
func (r *Rack) tubePhosphor() (linedraw.Phosphor, bool) {
	if r.selector != "" && r.model() == attractor.OscilloscopeModel {
		return attractor.OscilloscopeTube(r.number, r.pictureSettings()).Phosphor, true
	}
	return r.phosphor()
}

// tubeView has v see the tube of the Oscilloscope whole in a scene aspect times as wide as
// it is high, if that is on and not in the lattice.
func (heard heard) tubeView(v *rasterview.View, lattice bool, aspect float64) {
	if heard.spot > 0 && !lattice {
		v.Scale, v.LineWidth = attractor.OscilloscopeScale(aspect), heard.spot
	}
}

// lineWidth is LINE's in pixels, or the Oscilloscope's spot.
func (heard heard) lineWidth(line float64) int {
	if heard.spot > 0 {
		return heard.spot
	}
	return max(1, int(math.Round(line)))
}

// graticuleLook is o for the graticule behind the trace: flat gray for the Stereo
// Embedding, and for the Oscilloscope white, which the tube colors.
func (heard heard) graticuleLook(o attractor.DrawOptions) attractor.DrawOptions {
	o.Gradient = rasterview.Gradient{Colors: 1, Base: attractor.GraticuleColor}
	if heard.spot > 0 {
		o.Gradient.Base, o.View.LineWidth = [3]float32{1, 1, 1}, 1
	}
	return o
}

// beamHaloed reports whether model key's beam glows round its line, which adds up where
// lines lie close. The lines of a picture touch: each is only as bright as the picture.
func (r *Rack) beamHaloed(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return attractor.OnTube(key) && (key != attractor.OscilloscopeModel || r.analyzers.oscilloscope.of == nil)
}
