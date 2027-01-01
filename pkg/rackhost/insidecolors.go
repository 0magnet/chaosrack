package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Colors module and the model inside, on this rack (attractor/insidecolors.go).

// colorsModel is the model that the Colors module colors. The cells of a grid have
// colors of their own and one picture, whose model keeps those it opens with. Called
// with r.mu held.
func (r *Rack) colorsModel() string {
	n, shown := &r.videoIn.inside, r.model()
	if !n.on || attractor.GridCount(float32(r.number("view-n"))) > 1 {
		return shown
	}
	return attractor.ColorsModel(shown, n.model, r.number)
}

// insideColored reports whether that is the model inside.
func (r *Rack) insideColored() bool { return r.videoIn.inside.on && r.colorsModel() != r.model() }

// colorsModelFollow has the rings follow it when it has become another, once a frame.
func (r *Rack) colorsModelFollow() {
	if m := r.colorsModel(); m != r.analyzers.colorsOf {
		r.followMode(m)
	}
}

// gradient is how the model inside is colored, and by which source: by the Colors
// module, or as it opens.
func (n *insideFeed) gradient(r *Rack) (g rasterview.Gradient, src int) {
	src, many := attractor.InsideColors(n.model)
	g = rasterview.DefaultGradient()
	setSource(&g, src)
	if many >= 2 && g.Colors != 1 {
		g.Colors = many
	}
	if at, colors := int(r.number("gradient-source")), r.videoChannelColors(); r.insideColored() && attractor.InsideSourced(at, colors != nil) {
		g, src = r.look().gradient, at
		if attractor.SourcePictured(src) == rasterview.SourceCamera {
			g.Source, g.Camera = rasterview.SourceCamera, colors.RGBA()
			g.CameraFit = cameraFit(g.Camera.Rect.Size(), &g, attractor.SourceWraps(src))
		}
	} else if _, p := r.ruttBehindColors(); p != nil {
		g, src = p.Gradient(), p.Source
		setSource(&g, src)
	}
	g.BackNegative = r.insideColored() && r.backNegative()
	flow := 0.0
	if r.value("pause-sw") != "1" && attractor.RainbowFlows(n.model, src) {
		flow = attractor.RainbowFlow
	}
	g.Phase = n.rainbow.turn(flow, r.sound.now())
	return g, src
}

// sheetGradient is what a flat picture's levels are colored by. SRC has no say, off
// neither, as with the spectrogram by itself.
func (n *insideFeed) sheetGradient(r *Rack) rasterview.Gradient {
	g, _ := n.gradient(r)
	_, g.Colors = attractor.InsideColors(n.model)
	if r.insideColored() && attractor.InsideSourced(int(r.number("gradient-source")), r.videoChannelColors() != nil) {
		g.Colors = int(r.number("gradient-colors"))
	} else if _, p := r.ruttBehindColors(); p != nil {
		g.Colors = p.Colors
	}
	return g
}
