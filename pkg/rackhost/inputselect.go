package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The native half of the rack's inputs (attractor/inputselect.go).

// inputAt is the channel that INPUT stands at, or -1 on the scene. Called with r.mu held.
func (r *Rack) inputAt() int { return attractor.InputAt(r.value(attractor.InputSelect)) }

// inputAlone reports whether the bank is an input's, with model on the scene.
func (r *Rack) inputAlone(model string) bool { return attractor.InputAlone(model, r.inputAt()) }

// inputSet is INPUT turned: LAYER says whose the knobs are. Called with r.mu and the
// sound's lock held.
func (r *Rack) inputSet(string) (more [][2]string) {
	if r.inputAt() < 0 {
		return [][2]string{{attractor.InsideLayer, attractor.InsideLayerOuter}}
	}
	return [][2]string{{attractor.InsideLayer, attractor.InsideLayerInner}}
}

// inputFollow has INPUT stand at channel at, or on the scene, with nothing else turned.
// Called with r.mu held.
func (r *Rack) inputFollow(at int) {
	i, ok := r.byID[attractor.InputSelect]
	if !ok || r.inputAt() == at {
		return
	}
	r.ctls[i].Value = attractor.InputText(at)
	r.turn(&r.ctls[i])
}
