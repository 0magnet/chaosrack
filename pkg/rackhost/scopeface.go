package rackhost

import (
	"image"
	"sync"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/scope"
)

// Display's Graticule natively (the page's scopegrat_js.go): the ruled face behind a
// scope trace, face-on however the model is turned.

// scopeFaceShown reports whether model key is drawn on the face. Called with r.mu held.
func (r *Rack) scopeFaceShown(key string) bool {
	if key == attractor.OscilloscopeModel || r.value("scope-grat") == "0" {
		return false // the Oscilloscope has a face of its own
	}
	_, phosphor := r.phosphor()
	return phosphor || attractor.OnScopeFace(key)
}

// scopeFaceLines is each pass of the face, half of it 1 high.
var scopeFaceLines = sync.OnceValue(func() (faces [len(attractor.ScopeFacePasses)]attractor.Figure) {
	for i, pass := range attractor.ScopeFacePasses {
		f := attractor.Figure{Kind: attractor.FigureLines}
		for _, l := range scope.Graticule() {
			if l.W != pass.Weight {
				continue
			}
			at := uint16(len(f.Points)) //nolint:gosec // some dozens of lines
			f.Points = append(f.Points, [3]float64{float64(l.X0) / scope.HalfH, float64(l.Y0) / scope.HalfH},
				[3]float64{float64(l.X1) / scope.HalfH, float64(l.Y1) / scope.HalfH})
			f.Edges = append(f.Edges, at, at+1)
		}
		faces[i] = f
	}
	return faces
})

// scopeFace draws the face for a model drawn as o says, as high as it reaches along an axis:
// one picture a pass, or into o's Record. The part in front of the panel has none.
func (heard heard) scopeFace(o attractor.DrawOptions) (passes []*image.RGBA) {
	if !heard.faced || o.View.Cut.Side > 0 {
		return nil
	}
	o.Fit = axes(1)
	o.View.Scale *= heard.face
	o.View.AngleX, o.View.AngleY, o.View.AngleZ, o.View.Cut = 0, 0, 0, rasterview.Cut{}
	for i, f := range scopeFaceLines() {
		o.Gradient = rasterview.Gradient{Colors: 1, Base: attractor.ScopeFacePasses[i].Color}
		passes = append(passes, attractor.DrawFigure(f, 0, len(f.Edges), o))
	}
	return passes
}
