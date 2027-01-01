package rackhost

import (
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// sceneLook is how the model is drawn: the Layers · Colors module's gradient,
// the Display module's points and line, and the View module's pan.
type sceneLook struct {
	gradient rasterview.Gradient
	dots     bool
	line     float64    // Display's Line, in the page's pixels
	beads    int        // Display's Points: how many dots a line is broken into, 0 for none
	pan      [2]float64 // View's X and Y, in the model's units
	bg       [3]float32 // the Palette's bg tint
}

// look reads the modules that say how the model is drawn. Called with r.mu
// held.
//
// The gradient's source and map are the page's values for them: X, Y, Z and
// the trail are the renderer's sources too, and "off" is one color; the
// sources the page takes from audio (level, dB, pitch and the rest) are
// colored from the signal once the figure is made (audiocolor.go). The maps
// are the renderer's palettes and then the named colormaps, in the page's
// order.
func (r *Rack) look() sceneLook {
	g := rasterview.DefaultGradient()
	src := int(r.number("gradient-source"))
	setSource(&g, attractor.SourcePictured(src))
	if g.Source == rasterview.SourceCamera {
		if r.model() == attractor.VideoCubeModel && r.insideColored() {
			g.Source = 2 // the picture is the model's, not the edges'
		} else if cf := r.camFrame(); cf != nil {
			g.Camera = cf.RGBA()
		}
	}
	if g.Colors != 1 {
		if cols := int(r.number("gradient-colors")); cols >= 2 {
			g.Colors = cols
		}
	}
	g.Reverse = r.value("gradient-reverse") == "1"
	g.BackNegative = r.backNegative() && !r.insideColored()
	if f := r.number("rainbow-freq"); f > 0 {
		g.Freq = float32(f)
	}
	g.Shift = float32(r.number("palette-shift"))
	if g.Camera != nil && attractor.SourceWraps(src) {
		g.CameraFit = cameraFit(g.Camera.Rect.Size(), &g, true)
	}
	g.Drift = r.drift.turn(r.number("palette-drift"), r.sound.now())
	flow := 0.0
	if r.value("pause-sw") != "1" && attractor.RainbowFlows(r.model(), int(r.number("gradient-source"))) {
		flow = attractor.RainbowFlow
	}
	g.Phase = r.rainbow.turn(flow, r.sound.now())
	var bg [3]float32
	g.Base, g.Mid, g.Top, bg = r.swatches()
	return sceneLook{
		gradient: g,
		dots:     r.value("use-points") == "1",
		line:     r.number("line-width"),
		beads:    int(r.number("dash-duty")),
		pan:      [2]float64{r.number("pan-x"), r.number("pan-y")},
		bg:       bg,
	}
}

// The widths of a frame, in pixels, between which Line is in pixels as it is
// on the page, whose line is one screen pixel at Line 1 whatever its window.
const (
	pageWidth = 1000.0
	pageWide  = 1920.0
)

// lineWidth is Display's Line in pixels of a frame w wide: the page's own from
// a small window to a full HD screen, and its share of the frame outside that.
// It is never less than 0.3 of a pixel a step: a terminal's frame is a few
// hundred half cells across, and a share alone would leave Line 10 a single
// cell wide and the knob doing nothing.
func lineWidth(line float64, w int) int {
	scale := 1.0
	switch f := float64(w); {
	case f < pageWidth:
		scale = max(f/pageWidth, 0.3)
	case f > pageWide:
		scale = f / pageWide
	}
	return max(1, int(math.Round(line*scale)))
}

// dotted is an audio model's path drawn as DOTS has it, every vertex a point
// of the page's size, and any other figure, a game's too, as it was.
func (l sceneLook) dotted(f attractor.Figure, o attractor.DrawOptions, audio, game bool) (attractor.Figure, attractor.DrawOptions) {
	if f.DotSize > 1 {
		o.View.LineWidth = f.DotSize * int(linedraw.PointSize(o.View.LineWidth))
		return f, o
	}
	spot := len(f.Points) == 1 && f.Kind == attractor.FigurePoints // the beam at rest
	if !l.dots && !spot || !audio || game || f.Kind != attractor.FigurePath && f.Kind != attractor.FigurePoints {
		return f, o
	}
	f.Kind = attractor.FigurePoints
	o.View.LineWidth = int(linedraw.PointSize(o.View.LineWidth))
	return f, o
}

// flowValues is each flow constant's value as the rack holds it, keyed by the
// variable the integrator reads. Called with r.mu held.
func (r *Rack) flowValues() map[*float32]float32 {
	out := make(map[*float32]float32, len(r.flowDials))
	for i := range r.flowDials {
		d := &r.flowDials[i]
		text := r.ctls[d.control].Value
		if shared, ok := r.grid.hand.shared[d.id]; ok {
			text = shared
		}
		n, ok := d.read(text)
		if !ok {
			continue
		}
		n = float32(r.exactly(&r.ctls[d.control], text, float64(n)))
		_, routed := r.mod.over[d.id]
		if _, celled := r.cellOver[d.id]; routed || celled {
			n = float32(r.number(d.id))
		}
		out[d.constant] = n
	}
	return out
}

// constantsAt is what model key's constants are turned to, all but the one
// left out, and the integrator: what a picture gathered over many frames is
// of. The knobs' own values, so a route moving one does not end it. Called
// with r.mu held.
func (r *Rack) constantsAt(key, except string) string {
	var b strings.Builder
	b.WriteString(key + "|" + strconv.Itoa(int(r.params.Integrator())))
	for _, p := range dynamics.Constants(key) {
		if p.ID != except {
			b.WriteString("|" + r.value(p.ID))
		}
	}
	if key == dynamics.CustomKey {
		for i := range 4 {
			b.WriteString("|" + r.custom.Equation(i))
		}
		for _, name := range r.custom.Params() {
			b.WriteString("|" + r.value("custom-"+name))
		}
	}
	return b.String()
}

// swatches are the Palette's colors as its color knobs dial them: the start,
// middle and end a gradient mixes through, and the background's tint. A
// knob the catalog does not have keeps the page's default. Called with r.mu
// held.
func (r *Rack) swatches() (base, mid, top, bg [3]float32) {
	g := rasterview.DefaultGradient()
	base, mid, top = g.Base, g.Mid, g.Top
	for _, s := range []struct {
		id  string
		out *[3]float32
	}{{"color-base", &base}, {"color-mid", &mid}, {"color-top", &top}, {"color-bg", &bg}} {
		hue, lvl := "ck-"+s.id+"-hue", "ck-"+s.id+"-lvl"
		_, okH := r.byID[hue]
		_, okL := r.byID[lvl]
		if !okH || !okL {
			continue
		}
		*s.out = attractor.KnobColor(r.number(hue), r.number(lvl)) // a grid cell's own, when it is swept
	}
	return base, mid, top, bg
}

// setSource points gradient g at the page's gradient source src: X, Y, Z
// and the trail are the renderer's sources too, and "off" is one color.
func setSource(g *rasterview.Gradient, src int) {
	switch src {
	case 0, 1, 2, 3, rasterview.SourceCamera:
		g.Source = src
	case 5:
		g.Colors = 1
	default:
		g.Source = 2
	}
}

// cameraFit is how a picture of size colors a model under g, over it or as if seen through it.
func cameraFit(size image.Point, g *rasterview.Gradient, wraps bool) *rasterview.CameraFit {
	f := &rasterview.CameraFit{Screen: !wraps}
	f.Scale, f.Middle = attractor.InsideVideo(size.X, size.Y, g.Freq, g.Shift)
	if f.Screen {
		f.Scale = [2]float32{g.Freq, g.Freq}
	}
	return f
}

// paletteDriftClock is how far DRIFT has turned the palette, as the page's
// paletteDriftState keeps it.
type paletteDriftClock struct {
	phase float64
	at    time.Time
}

// turn moves the palette on at rate crossings a second to now, a quarter
// second at most, and is how far it has turned.
func (d *paletteDriftClock) turn(rate float64, now time.Time) float32 {
	if !d.at.IsZero() && now.After(d.at) {
		d.phase = colormap.DriftStep(d.phase, rate, min(now.Sub(d.at).Seconds(), 0.25))
	}
	d.at = now
	return float32(d.phase)
}

// beaded is figure f with its line broken into the look's dots, evenly along
// it, as the page's shader breaks it. A line of fewer points stays whole, and
// the picture is framed to the whole line either way.
func (l sceneLook) beaded(f attractor.Figure, o attractor.DrawOptions) (attractor.Figure, attractor.DrawOptions) {
	if f.Kind != attractor.FigurePath || l.beads < 1 || l.beads >= len(f.Points) {
		return f, o
	}
	if o.Fit == nil {
		o.Fit = f.Points
	}
	line := f
	f.Kind = attractor.FigurePoints
	f.Points, f.Ages, f.Colors, f.Lights = make([][3]float64, l.beads), nil, nil, nil
	if line.Ages != nil {
		f.Ages = make([]float32, l.beads)
	}
	if line.Colors != nil {
		f.Colors = make([][3]float32, l.beads)
	}
	if line.Lights != nil {
		f.Lights = make([]float32, l.beads)
	}
	for i := range f.Points {
		at := i * len(line.Points) / l.beads
		f.Points[i] = line.Points[at]
		if line.Lights != nil {
			f.Lights[i] = line.Lights[at]
		}
		if line.Ages != nil {
			f.Ages[i] = line.Ages[at]
		}
		if line.Colors != nil {
			f.Colors[i] = line.Colors[at]
		}
	}
	if f.DotSize > 1 {
		o.View.LineWidth *= f.DotSize
	}
	return f, o
}
