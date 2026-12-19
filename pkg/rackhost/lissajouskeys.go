package rackhost

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// addLissajousKeys adds the Lissajous model's KEYS switch when the catalog
// lacks it, and gives a captured one its link key, which the page keeps
// outside its link table, and the model bank's module, which the capture
// gave it none of (attractor.LissajousKeysID).
func (r *Rack) addLissajousKeys() {
	if i, have := r.byID[attractor.LissajousKeysID]; have {
		c := &r.ctls[i]
		if c.PermaKey == "" {
			c.PermaKey = attractor.LissajousKeysLink
		}
		if c.Module == "" {
			c.Module = modelModule
		}
		return
	}
	r.byID[attractor.LissajousKeysID] = len(r.ctls)
	r.ctls = append(r.ctls, racktui.Control{ControlInfo: controlspec.ControlInfo{
		ID: attractor.LissajousKeysID, Label: "keys", Max: 1, Step: 1, IsSwitch: true,
		PermaKey: attractor.LissajousKeysLink, Module: modelModule,
	}, Value: "0"})
}

// keysSounding is every key sounding as if pressed, lowest first.
func (s *sound) keysSounding() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []int
	for m := range s.keys.lit() {
		out = append(out, m)
	}
	slices.Sort(out)
	return out
}

// lissajousKeysSet throws KEYS from the head's switch. Called with r.mu and
// the sound's lock held, so it writes the control itself rather than through
// set, which takes the sound's lock.
func (r *Rack) lissajousKeysSet(on bool) {
	i, ok := r.byID[attractor.LissajousKeysID]
	if !ok {
		return
	}
	r.ctls[i].Value = map[bool]string{true: "1", false: "0"}[on]
	r.refigure.Store(true)
}
