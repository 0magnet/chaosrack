package rackhost

import (
	"fmt"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// skinMade is the last mesh of SKIN's, kept until what it is made from changes.
type skinMade struct {
	from  string
	verts []float32
	idx   []uint16
	ok    bool
}

// skinnable reports whether SKIN paints model key as it stands. Called with r.mu
// held.
func (r *Rack) skinnable(key string) bool {
	return attractor.ModelOf(key).Skin || key == "custom" && r.custom.ShapeSkinned()
}

// skinMesh is the surface that SKIN paints on model key as it stands, with roll
// the torus tube's phase, and whether it has one.
func (r *Rack) skinMesh(key string, roll float64) ([]float32, []uint16, bool) {
	knob := r.knobs()
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.skinnable(key) {
		return nil, nil, false
	}
	if v := r.analyzers.figures[key]; v != nil { // it moves
		f, ok := v.fig.(attractor.SkinnedFigure)
		if !ok {
			return nil, nil, false
		}
		s := f.Skin()
		return s.Vertices, s.Triangles, len(s.Triangles) > 0
	}
	if key == attractor.VideoCubeModel {
		f := r.camPicture()
		shows, turn := attractor.VideoCubeShows(key, r.videoIn.inside.on, knob), attractor.Turn(poseOf(r.viewAngle))
		if shows == attractor.VideoCubeWindow {
			turn = r.insideOuter()
		}
		s := attractor.VideoSolidOf(knob).Skin(shows, turn, float64(f.W)/float64(max(f.H, 1)))
		return s.Vertices, s.Triangles, true
	}
	from := fmt.Sprint(key, roll)
	if key == "custom" {
		from += r.custom.ShapeKey()
	}
	for _, k := range attractor.ModelOf(key).Knobs {
		from += fmt.Sprint(" ", knob(k.ID))
	}
	m := &r.skinKept
	if m.from != from {
		if m.from = from; key == "custom" {
			s := r.custom.ShapeSkin()
			m.verts, m.idx, m.ok = s.Vertices, s.Triangles, true
		} else {
			m.verts, m.idx, m.ok = attractor.SkinMesh(key, knob, roll)
		}
	}
	return m.verts, m.idx, m.ok && len(m.idx) > 0
}

func (r *Rack) skinnableNow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.skinnable(key)
}
