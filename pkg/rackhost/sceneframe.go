package rackhost

import (
	"image"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/ripple"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// sceneRecord is what drawScene hands over for the GPU instead of a picture.
type sceneRecord struct {
	frame    *sceneframe.Frame
	used     bool // the model was recorded
	glow     float64
	persist  bool
	backdrop *image.RGBA
	tint     [3]float32
	// near is the part of the model nearer than the Fore knob's cut, where there is one.
	near *sceneframe.Frame
	// around is what the front of the model may cover, the panel with it, in the
	// frame's pixels.
	around image.Rectangle
}

// record is fig and what was heard recorded for the GPU, as draw draws them:
// the graticule first, under the trace, and LINE S's crossings last, over it.
func (heard heard) record(fig attractor.Figure, n int, o attractor.DrawOptions) *image.RGBA {
	heard.scopeFace(o)
	if len(heard.grat.Edges) > 0 {
		attractor.DrawFigure(heard.grat, 0, len(heard.grat.Edges), heard.graticuleLook(o))
	}
	m := attractor.DrawFigure(fig, 0, n, o)
	if len(heard.overlay.Points) > 0 {
		ov := o
		ov.Gradient = rasterview.Gradient{Colors: 1, Base: sectGold}
		if ov.Fit == nil {
			ov.Fit = fig.Points
		}
		attractor.DrawFigure(heard.overlay, 0, len(heard.overlay.Points), ov)
	}
	return m
}

// SceneFrame is the model w x h, square pixels, for a GPU to draw
// (pkg/sceneframe): its lines and pictures at that size, with what the CPU
// scene does to a frame after drawing it, as Scene draws it.
func (r *Rack) SceneFrame(w, h int) (*sceneframe.Frame, error) {
	return r.SceneFrameAmong(w, h, image.Rect(0, 0, w, h))
}

// SceneFrameAmong is SceneFrame in a window whose panel the front of the model may
// cover: around is the scene and the panel, in the frame's pixels.
func (r *Rack) SceneFrameAmong(w, h int, around image.Rectangle) (*sceneframe.Frame, error) {
	r.looksStep()
	if m := r.scene.captured.Swap(nil); m != nil {
		// The GPU's last picture, for the take.
		r.mu.Lock()
		pic := picOfRGBA(m)
		if rw, rh := recSize(w, h, 1); pic.W != rw || pic.H != rh {
			pic = shrink(pic, rw, rh) // taken at the video's size (videoout.go)
		}
		r.recordFrame(pic)
		r.mu.Unlock()
	}
	f := &sceneframe.Frame{Size: image.Pt(w, h), Background: [3]uint8{sceneBack.R, sceneBack.G, sceneBack.B}}
	rec := &sceneRecord{frame: f, around: around}
	_, err := r.drawScene(w, h, 1, rec)
	f.Glow, f.Persist, f.Backdrop, f.Tint = rec.glow, rec.persist, rec.backdrop, rec.tint
	f.Crossfade = r.looksCrossfade(w, h)
	r.mu.Lock()
	fore := r.foreNow()
	p, on := r.tubePhosphor()
	powered := r.powered()
	on = on && powered
	if r.waterOn() && powered {
		d := r.waterSettings()
		r.water.step(r.sound.now(), r.waterDrive(), d, r.chance)
		f.Water = r.water.surface(w, h, d)
	}
	at := r.sound.now()
	recording := r.rec.on
	recDue, vid := r.rec.due(at), r.video
	outSize, outDue := r.looksOutputWants(w, h, at)
	vidDue := vid.due(at)
	stillDue := !recDue && !vidDue && r.stillTake()
	if recDue || vidDue || stillDue || outDue && powered {
		if outDue = outDue && !recDue && !vidDue && !stillDue && powered; outDue {
			f.CaptureSize = outSize
		} else {
			f.CaptureSize = image.Pt(recSize(w, h, 1))
		}
		if stillDue {
			f.CaptureSize = image.Pt(w, h)
		}
		if vidDue {
			f.CaptureSize = image.Pt(fitSize(w, h, vid.w, vid.h)) // its shape kept, letterboxed after
		}
		f.Capture = func(m *image.RGBA) {
			if outDue {
				r.looksOutputTake(m, at)
			}
			if stillDue {
				r.stillSave(m)
			}
			if recDue {
				r.scene.captured.Store(m)
			}
			if vidDue {
				vid.keepRGBA(m, at)
			}
		}
	}
	r.mu.Unlock()
	if powered {
		f.Cells = append(f.Cells, r.gridMarkCells(w, h, recording)...)
		if pic := r.measurePicture(w, h); pic != nil && !recording {
			f.Cells = append(f.Cells, noteCell(pic, pic.Rect))
		}
	}
	now := r.sound.now()
	r.scene.mu.Lock()
	r.scene.crt = crtState{} // the GPU keeps the afterglow
	if on {
		frames := 1.0
		if rec.near != nil {
			frames = afterglowGone
		} else if !r.scene.crtGPUAt.IsZero() {
			frames = linedraw.FramesSince(now.Sub(r.scene.crtGPUAt).Seconds())
		}
		f.Phosphor = &sceneframe.Phosphor{Tube: p, Frames: frames}
		r.scene.crtGPUAt = now
	} else {
		r.scene.crtGPUAt = time.Time{}
	}
	r.scene.mu.Unlock()
	if powered {
		fore.frontMake(rec)
	}
	return f, err
}

// afterglowGone is more frames than a tube's light lasts. The afterglow is off while
// the Fore knob cuts the model, as on the page.
const afterglowGone = 1e6

// surface is the tank's heights for a w by h frame to be seen through, as
// refract reads them. Called with r.mu held.
func (wa *waterLens) surface(w, h int, d attractor.WaterSettings) *sceneframe.Water {
	if wa.field == nil || w <= 0 || h <= 0 {
		return nil
	}
	if tk, ok := wa.field.(*ripple.Tank); ok {
		tk.Aspect = float32(w) / float32(h)
	}
	g := attractor.WaterGrid
	hs := make([]float32, g*g)
	for y := range g {
		for x := range g {
			hs[y*g+x] = min(max(wa.field.Height(x, y), -1), 1)
		}
	}
	ca := wa.field.CellAspect()
	water := &sceneframe.Water{Grid: g, Heights: hs, Amount: d.Amount / attractor.WaterGridFD, Aspect2: ca * ca}
	if wa.mirror > 0 {
		water.Mirror, water.MirrorScale = attractor.WaterReflectance, wa.mirror
	}
	water.Foam = attractor.FoamBubbles(nil, wa.froth, g, g)
	return water
}

// picOfRGBA is m as a scene picture.
func picOfRGBA(m *image.RGBA) *rackpic.Image {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	p := &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
	for y := range h {
		row := m.Pix[m.PixOffset(m.Rect.Min.X, m.Rect.Min.Y+y):]
		for x := range w {
			copy(p.Px[3*(y*w+x):3*(y*w+x)+3], row[4*x:4*x+3])
		}
	}
	return p
}

// recordOne records fig, the model in one cell, in frame for the GPU, as
// drawScene draws it with draw1. Called with s.mu held and not r.mu.
func (r *Rack) recordOne(key string, fig attractor.Figure, o attractor.DrawOptions, src int,
	draw1 func(attractor.Figure, attractor.DrawOptions) *image.RGBA, frame *sceneframe.Frame,
) {
	c := sceneframe.Cell{At: image.Rect(0, 0, o.Width, o.Height)}
	c.Lines.Size, c.Lines.Halo, c.Lines.ModelsWanted = c.At.Size(), attractor.OnTube(key), true
	o.View.Record = &c.Lines
	r.mu.Lock()
	fig = r.audioColored(fig, &o.Gradient, src, 0)
	r.mu.Unlock()
	draw1(fig, o)
	surfaceRecord(&c, fig, o)
	frame.Cells = append(frame.Cells, c)
}

// flatPicture is a flat model's picture w by h on bg (pictureCells), or,
// with rec set, the picture recorded in rec for the GPU and no image.
func flatPicture(h heard, v rasterview.View, g gridSet, w, ht int, bg [3]float32, bd *image.RGBA, rec *sceneRecord, own stageDraw) *rackpic.Image {
	if h.boxed {
		return videoPicture(h, v, g, w, ht, bg, bd, rec, own)
	}
	if rec != nil {
		recordPictureCells(h, v, g, w, ht, rec.frame, own)
		rec.used, rec.backdrop, rec.tint = true, bd, bg
		return nil
	}
	img := &rackpic.Image{W: w, H: ht, Px: make([]byte, 3*w*ht)}
	toPixels(img, bg, withBackdrop(pictureCells(h, v, g, w, ht, own), bd))
	return img
}
