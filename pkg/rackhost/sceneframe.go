package rackhost

import (
	"image"
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// sceneRecord is what drawScene hands over for the GPU instead of a picture.
type sceneRecord struct {
	lines    *rasterview.Lines
	used     bool // the lines were recorded: the GPU draws this model
	glow     float64
	persist  bool
	backdrop *image.RGBA
	tint     [3]float32
}

// record is fig and what was heard recorded for the GPU, as draw draws them:
// the graticule first, under the trace, and LINE S's crossings last, over it.
func (heard heard) record(fig attractor.Figure, n int, o attractor.DrawOptions) *image.RGBA {
	if len(heard.grat.Edges) > 0 {
		og := o
		og.Gradient = rasterview.Gradient{Colors: 1, Base: attractor.GraticuleColor}
		og.View.BackDim = 0
		attractor.DrawFigure(heard.grat, 0, len(heard.grat.Edges), og)
	}
	m := attractor.DrawFigure(fig, 0, n, o)
	if len(heard.overlay.Points) > 0 {
		ov := o
		ov.Gradient = rasterview.Gradient{Colors: 1, Base: sectGold}
		ov.View.BackDim = 0
		if ov.Fit == nil {
			ov.Fit = fig.Points
		}
		attractor.DrawFigure(heard.overlay, 0, len(heard.overlay.Points), ov)
	}
	return m
}

// SceneFrame is the model w x h, square pixels, for a GPU to draw
// (pkg/sceneframe): its lines at that size where the GPU can draw them,
// and otherwise the picture drawn on the CPU at half that size, as Scene
// draws it.
func (r *Rack) SceneFrame(w, h int) (*sceneframe.Frame, error) {
	r.mu.Lock()
	cpu := r.rec.on || r.waterOn()
	r.mu.Unlock()
	r.scene.mu.Lock()
	cpu = cpu || r.scene.cpuNeeded
	r.scene.mu.Unlock()
	if !cpu {
		f := &sceneframe.Frame{Background: [3]uint8{sceneBack.R, sceneBack.G, sceneBack.B}}
		rec := &sceneRecord{lines: &f.Lines}
		f.Lines.Size = image.Pt(w, h)
		_, err := r.drawScene(w, h, 1, rec)
		if rec.used {
			f.Glow, f.Persist, f.Backdrop, f.Tint = rec.glow, rec.persist, rec.backdrop, rec.tint
			r.mu.Lock()
			p, on := r.phosphor()
			r.mu.Unlock()
			now := r.sound.now()
			r.scene.mu.Lock()
			r.scene.crt = crtState{} // the GPU keeps the afterglow
			if on {
				frames := 1.0
				if !r.scene.crtGPUAt.IsZero() {
					frames = math.Min(now.Sub(r.scene.crtGPUAt).Seconds()*60, 600)
				}
				f.Phosphor = &sceneframe.Phosphor{Color: [3]float64{p.TR, p.TG, p.TB}, Keep: [3]float64{p.KR, p.KG, p.KB}, Frames: frames}
				r.scene.crtGPUAt = now
			} else {
				r.scene.crtGPUAt = time.Time{}
			}
			r.scene.mu.Unlock()
			return f, err
		}
	}
	r.scene.mu.Lock()
	r.scene.crtGPUAt = time.Time{}
	r.scene.mu.Unlock()
	m, err := r.Scene(max(w/2, 1), max(h/2, 1), 1)
	return &sceneframe.Frame{Image: m}, err
}
