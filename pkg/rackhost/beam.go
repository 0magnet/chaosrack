package rackhost

import (
	"math"
	"slices"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// Model Out's B and C, the vector display (attractor's beampath.go): with B a
// beam runs round the figure at SPD's speed and a frame shows the stretch it
// covered, and with C it is measured and heard as the camera sees it. Model Out
// plays the same beam, a solid by it always.

// beamView is the beam on the scene.
type beamView struct {
	trace attractor.BeamTrace
	on    bool
	hzAt  time.Time    // when the readout was last measured
	trail [][3]float64 // the trail Model Out plays, and room for the next
	spare [][3]float64
}

// beamSettings are B, C and SPD.
type beamSettings struct {
	draws, camera bool
	speed         float64 // as a share of the beam's at SPD 0
}

// beamSettings reads them, for model key. Called with r.mu held.
func (r *Rack) beamSettings(key string, dots, ring, inLat bool) beamSettings {
	return beamSettings{
		draws:  r.value("mo-beam") == "1" && attractor.BeamTraceable(key) && !dots && !ring && !inLat,
		camera: r.value("mo-cam") == "1",
		speed:  math.Pow(2, r.number("mo-spd")/12),
	}
}

// beamFigure is fig as the beam draws it dt seconds on, or fig itself with the
// beam off, and gives Model Out what it plays of it. o is what fig is drawn
// with. Called with s.mu held and not r.mu.
func (r *Rack) beamFigure(key string, fig attractor.Figure, o attractor.DrawOptions, set beamSettings, dt float64) attractor.Figure {
	b := &r.scene.beam
	r.mu.Lock()
	beamed, hz := false, 0.0
	var cycled bool
	if v := r.analyzers.figures[key]; v != nil {
		beamed = attractor.FigureBeamed(v.fig)
		var c attractor.CycledFigure
		if c, cycled = v.fig.(attractor.CycledFigure); cycled && len(c.Cycle().Places) > 0 {
			hz = c.Cycle().Hz * set.speed
		}
	}
	heard, _ := r.modelHeard()
	r.mu.Unlock()
	beam, trail := attractor.ModelOutRound(key, set.draws, beamed)
	if cycled && !set.draws {
		beam, trail = false, false // it has a waveform of its own
	}
	if beam {
		b.trace.FigureSet(fig)
		if set.camera {
			b.trace.CameraFrame(o)
		} else {
			b.trace.ModelFrame([3]float64{}, r.scene.framing.reach)
		}
	}
	if heard == key {
		switch {
		case beam:
			r.roundSet(key, &b.trace)
		case trail:
			if r.scene.fig.Kind == attractor.FigurePoints {
				b.trailSet(r, key, r.scene.fig.Points)
			} else {
				b.trailSet(r, key, fig.Points)
			}
		default:
			r.roundPut(modelRound{})
		}
	}
	if now := r.sound.now(); now.Sub(b.hzAt).Milliseconds() >= attractor.BeamHzEveryMs || now.Before(b.hzAt) {
		b.hzAt = now
		if beam {
			hz = b.trace.Hz(attractor.BeamSpeed * set.speed)
		}
		r.mu.Lock()
		_, says := attractor.BeamHzSays(len(attractor.ModelOf(key).Readouts))
		r.analyzers.ro.hz = says(hz)
		r.mu.Unlock()
	}
	if b.on != set.draws {
		b.on = set.draws
		b.trace.Restart()
	}
	if !set.draws {
		return fig
	}
	if !(dt > 0) || dt > 0.25 {
		dt = 1.0 / 60 // the first frame, or one after a stall
	}
	return b.trace.Drawn(attractor.BeamSpeed * set.speed * dt)
}

// roundSet has Model Out go round trace, the figure of model key, if that is
// news to it.
func (r *Rack) roundSet(key string, trace *attractor.BeamTrace) {
	circuit, changed := trace.Circuit()
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	if at := &r.sound.model.round; changed || at.key != key || !at.beam.Sounds() {
		*at = modelRound{key: key, beam: circuit}
	}
}

// roundPut gives Model Out round.
func (r *Rack) roundPut(round modelRound) {
	r.sound.mu.Lock()
	r.sound.model.round = round
	r.sound.mu.Unlock()
}

// trailSet has Model Out play pts, the trail of model key.
func (b *beamView) trailSet(r *Rack, key string, pts [][3]float64) {
	if !slices.Equal(pts, b.trail) {
		b.trail, b.spare = b.spare[:0], b.trail
		b.trail = append(b.trail, pts...)
	}
	r.roundPut(modelRound{key: key, trail: b.trail})
}

// stageHeard has Model Out play the figure of the focused cell's own model.
// Called with r.mu and s.mu held.
func (r *Rack) stageHeard(model string, fig attractor.Figure, fit attractor.GridModelFit) {
	b := &r.grid.stages.beam
	if _, flow := dynamics.FlowFor4(model); flow {
		return
	}
	switch beam, trail := attractor.ModelOutRound(model, false, false); {
	case beam:
		b.trace.FigureSet(fig)
		b.trace.ModelFrame(fit.Mid, fit.Reach)
		r.roundSet(model, &b.trace)
	case trail:
		b.trailSet(r, model, fig.Points)
	default:
		r.roundPut(modelRound{})
	}
}
