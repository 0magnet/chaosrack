package rackhost

import (
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// heardLinesView is a model with Lines that the sound or the keys shape
// (attractor.HeardLines).
type heardLinesView struct {
	key   string
	lines attractor.HeardLines
	read  [2]int
	last  time.Time
	// moved is that the last drawing had the sound in it, and held what the
	// keys had made of it. still is that this one is to be framed.
	moved, still bool
	held         string
	knobs        []float64
}

// heardLinesNow gives model key the sound and the keys since the last frame,
// and reports whether it is to be drawn anew. nil is a model that hears
// nothing as its knobs stand. Called with r.mu held.
func (r *Rack) heardLinesNow(key string) (v *heardLinesView, anew bool) {
	v = &r.analyzers.lines
	if v.key != key {
		*v = heardLinesView{key: key, lines: attractor.NewHeardLines(key)}
	}
	if v.lines == nil {
		return nil, false
	}
	v.knobs = r.modelKnobs(key)
	k := v.knobs
	if !v.lines.Listens(k) {
		return nil, false
	}
	now := r.sound.now()
	dt := min(max(now.Sub(v.last).Seconds(), 0), 1)
	v.last = now
	left, right, _, _ := r.sound.fourSince(&v.read)
	paused := r.value("pause-sw") == "1"
	if !paused {
		v.lines.Hear(attractor.FoldChan(0, left, right), sampleRate, dt)
	}
	v.lines.Keys(r.sound.keysSounding())
	held, moves := v.lines.Held(k), v.lines.Moves(k)
	anew = held != v.held || (moves || v.moved) && !paused
	v.held, v.moved = held, moves
	return v, anew
}

// modelKnobs are the values of model key's knobs, in their order, as a route
// has them. Called with r.mu held.
func (r *Rack) modelKnobs(key string) []float64 {
	knobs := attractor.ModelOf(key).Knobs
	out := make([]float64, len(knobs))
	for i, k := range knobs {
		out[i] = r.number(k.ID)
	}
	return out
}

// cell is the model in a cell of the Grid, at knob's values.
func (v *heardLinesView) cell(knob func(id string) float64) attractor.Figure {
	knobs := attractor.ModelOf(v.key).Knobs
	k := make([]float64, len(knobs))
	for i, of := range knobs {
		k[i] = knob(of.ID)
	}
	return attractor.HeardFigure(v.lines, k, v.still)
}

// linesListen reports whether model key is one whose knobs have it follow the
// rack's signal. Called with r.mu held.
func (r *Rack) linesListen(key string) bool {
	h := attractor.NewHeardLines(key)
	return h != nil && h.Listens(r.modelKnobs(key))
}
