package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// soundFigureView is a native attractor.SoundFigure, and the signals it has
// heard.
type soundFigureView struct {
	fig   attractor.SoundFigure
	read  [2]int // the samples of the rack's signal and of the sends read up to
	clock followClock
	keys  int // the keys struck it was told of (attractor.StrikeLog)
}

// newSoundFigures are the SoundFigures, by their models.
func newSoundFigures() map[string]*soundFigureView {
	out := map[string]*soundFigureView{}
	for _, key := range attractor.SoundFigures {
		out[key] = &soundFigureView{fig: attractor.NewSoundFigure(key)}
	}
	return out
}

// figuresRead has the figures that are of other models' knobs read this rack's.
func (r *Rack) figuresRead() {
	for _, v := range r.analyzers.figures {
		if f, ok := v.fig.(attractor.ReadingFigure); ok {
			f.KnobsReadBy(r.number)
		}
	}
}

// soundFigure is model key now, one of the SoundFigures, at the panel's
// knobs, and the sphere it is framed to. Called with r.mu held.
func (r *Rack) soundFigure(key string) (attractor.Figure, [][3]float64) {
	v := r.analyzers.figures[key]
	held := r.sound.keysSounding()
	r.sound.mu.Lock()
	struck := r.sound.keys.strikes.Since(&v.keys)
	r.sound.mu.Unlock()
	attractor.KeysPressed(v.fig, held, struck)
	fig, reach := r.soundFigureOf(key, v, func() [4][]float32 {
		l, rt, a, b := r.sound.fourSince(&v.read)
		return [4][]float32{l, rt, a, b}
	})
	if c, ok := v.fig.(attractor.CycledFigure); ok {
		r.cycleSet(key, c.Cycle())
	}
	return fig, reach
}

// soundFigureOf is model key's view v, moved on by the sound fresh gives it.
// Called with r.mu held.
func (r *Rack) soundFigureOf(key string, v *soundFigureView, fresh func() [4][]float32) (attractor.Figure, [][3]float64) {
	for _, k := range attractor.ModelOf(key).Knobs {
		v.fig.Set(k.ID, float32(r.number(k.ID)))
	}
	if p, ok := v.fig.(attractor.PacedFigure); ok {
		sub, scale := speedSteps(r.number("speed-slider"))
		if r.value("pause-sw") == "1" {
			sub = 0
		}
		p.Pace(int(r.number("trail-slider")), float64(sub)*scale)
	}
	v.fig.Hear(fresh(), sampleRate)

	attractor.FigureSeenFrom(v.fig, poseOf(r.viewAngle), r.viewEye)
	fig := r.beamRested(v.fig, v.fig.FigureNext(float64(v.clock.frames(r.sound.now()))/60))
	if n, ok := v.fig.(attractor.NotingFigure); ok {
		r.figureNotes(n.NotesStruck())
	}
	if o, ok := v.fig.(attractor.Outlined); ok {
		fig.Outline = o.Outline()
	}
	return fig, axes(v.fig.Reach())
}

// beamRested is f, a frame of v: one drawn by the beam goes with its sound
// (attractor.Figure.BeamRested).
func (r *Rack) beamRested(v attractor.SoundFigure, f attractor.Figure) attractor.Figure {
	if f.Kind != attractor.FigurePath {
		return f
	}
	return f.BeamRested(reachOf(f.Points)/v.Reach(), r.beamRest())
}

// soundFigureCell is model key's figure in the Grid's cell place, from 1, as it
// stands, at the knobs over has beside the panel's, which it is left at. Called
// with r.mu and cellOver held.
func (r *Rack) soundFigureCell(key string, place int, over map[string]float64) attractor.Figure {
	fig := r.analyzers.figures[key].fig
	for id, v := range over {
		fig.Set(id, float32(v))
	}
	attractor.FigureCell(fig, place)
	f := r.beamRested(fig, fig.FigureNext(0))
	attractor.FigureCell(fig, 0)
	if f.Surface != nil {
		// The model draws every cell on the one surface; this cell keeps its own.
		f.Surface = f.Surface.Copy()
	}
	r.cellOver = nil
	for id := range over {
		fig.Set(id, float32(r.number(id)))
	}
	r.cellOver = over
	return f
}

// surfaceRecord records fig's surface in c, as attractor.DrawFigure draws it
// under o.
func surfaceRecord(c *sceneframe.Cell, fig attractor.Figure, o attractor.DrawOptions) {
	if tris, pic := attractor.SurfaceTriangles(fig, o); len(tris) > 0 {
		c.Quads = append(c.Quads, sceneframe.Quad{Pic: pic, Triangles: tris, Smooth: fig.Surface.Clear})
	}
}

// fourSince is the rack's signal and the two sends made since read, moved on
// to now, sample for sample: the shorter pair is the newer, and is given
// silence before it.
func (s *sound) fourSince(read *[2]int) (l, r, a, b []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leadSet()
	// The sends are read as the speakers play them too, not as they are made.
	defer func(lead int) { s.mod.lead = lead }(s.mod.lead)
	s.mod.lead = s.rack.lead
	l, r, read[0] = s.rack.since(read[0])
	a, b, read[1] = s.mod.since(read[1])
	n := max(len(l), len(a))
	pad := func(x []float32) []float32 {
		if len(x) == n {
			return x
		}
		return append(make([]float32, n-len(x), n), x...)
	}
	return pad(l), pad(r), pad(a), pad(b)
}
