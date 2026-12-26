package attractor

import (
	"fmt"
	"slices"

	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/implicit"
)

// HeardLines draws a model that has Lines while its knobs have the sound or the
// keys shape it. A rack keeps one, and gives it the rack's signal and the keys
// that sound each frame.
type HeardLines interface {
	// Listens reports whether the knobs k have it follow the sound or the keys.
	// While they do not, the model's own Lines draw it.
	Listens(k []float64) bool
	// Hear takes the next samples of the rack's signal and the seconds they took.
	Hear(signal []float32, rate int, dt float64)
	// Keys are the notes that sound, and none is the last ones again.
	Keys(held []int)
	// Moves reports whether the picture is another than the last at the same
	// knobs, and Held names what the keys have made of it.
	Moves(k []float64) bool
	Held(k []float64) string
	// Lines is the drawing now. It is good until the next at the same knobs.
	Lines(k []float64) geom.Lines
	// Still is the drawing in silence, which the view is framed by.
	Still(k []float64, draft bool) geom.Lines
}

// NewHeardLines is what model key hears with, or nil for one that does not.
func NewHeardLines(key string) HeardLines {
	if m := ModelOf(key); m.Heard != nil {
		return m.Heard()
	}
	return nil
}

// HeardFigure is what h draws at the knobs k, or in silence when still, as a
// figure of its own.
func HeardFigure(h HeardLines, k []float64, still bool) Figure {
	if still || !h.Moves(k) {
		return linesFigure(h.Still(k, false))
	}
	f := linesFigure(h.Lines(k))
	f.Edges = slices.Clone(f.Edges)
	return f
}

// periodicRipple, periodicSpeed and periodicChord are the places of the
// Minimal Surfaces' RIPPLE, SPEED and CHORD among its knobs.
const (
	periodicRipple = 7 + iota
	periodicSpeed
	periodicChord
	periodicKnobs
)

// periodicHeard is the Minimal Surfaces with the sound and the keys on them:
// RIPPLE and CHORD.
type periodicHeard struct {
	loud    implicit.Loudness
	surface implicit.Rippled
	across  [3]float64
	chord   string
}

func (*periodicHeard) Listens(k []float64) bool {
	return len(k) >= periodicKnobs && (k[periodicRipple] > periodicRippleLeast || k[periodicChord] > 0.5)
}

// periodicRippleLeast is under a step of the RIPPLE knob.
const periodicRippleLeast = 0.001

func (p *periodicHeard) Hear(signal []float32, rate int, dt float64) {
	p.loud.Hear(signal, rate)
	p.loud.Advance(dt)
}

// Keys takes the notes' ratio by the rule of the Lissajous's KEYS switch.
func (p *periodicHeard) Keys(held []int) {
	if a, b, c, ok := LissajousChord(held); ok {
		p.across = [3]float64{float64(a), float64(b), float64(c)}
		p.chord = fmt.Sprint(a, ":", b, ":", c)
	}
}

func (p *periodicHeard) Moves(k []float64) bool {
	return k[periodicRipple] > periodicRippleLeast && !p.loud.Silent()
}

func (p *periodicHeard) Held(k []float64) string {
	if k[periodicChord] > 0.5 {
		return p.chord
	}
	return ""
}

// shape is the surface at the knobs k and the chord.
func (p *periodicHeard) shape(k []float64, draft bool) implicit.PeriodicShape {
	s := periodicShape(k, draft)
	if k[periodicChord] > 0.5 {
		s.Across = p.across
	}
	return s
}

func (p *periodicHeard) Lines(k []float64) geom.Lines {
	s := p.shape(k, false)
	speed := max(k[periodicSpeed], 0.1)
	return p.surface.Lines(s, func(distance float64) float64 {
		return s.Level + k[periodicRipple]*p.loud.Ring(distance, speed)
	})
}

func (p *periodicHeard) Still(k []float64, draft bool) geom.Lines {
	return implicit.Periodic(p.shape(k, draft))
}
