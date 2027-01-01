package rackhost

import (
	"errors"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/outline"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The Console's Power switch, as on the page (pkg/attractor rackpower_js.go):
// the mains of everything in the rack. This is the one place that knows
// whether it is on. Off, the panel is handed out unlit (unlit.go), nothing is
// drawn, heard or measured, and a hand turns only what is mechanical.

// powerFade is how long the sound takes to go and to come, in samples: short,
// and long enough not to click.
const powerFade = sampleRate / 50

// errUnpowered answers a program that has the rack play or record without
// power.
var errUnpowered = errors.New("the rack's Power switch is off")

// powered reports whether the rack has power. Called with r.mu held.
func (r *Rack) powered() bool { return r.value(controlspec.PowerID) != "0" }

// poweredNow is powered, for a caller without r.mu.
func (r *Rack) poweredNow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.powered()
}

// powerSet follows the Power switch. Called with r.mu held.
func (r *Rack) powerSet() {
	s := r.sound
	if r.powered() {
		s.mu.Lock()
		s.powerUp()
		s.mu.Unlock()
		for _, id := range []string{radioPower, videoPower} {
			if r.value(id) == "1" {
				r.soundSet(id)
			}
		}
		r.pic.Gen++
		r.full = r.pic.Gen
		return
	}
	// A take under way is finished and kept.
	if r.rec.on {
		r.recordEnd()
	}
	r.wavEnd()
	r.playerHalt()
	s.mu.Lock()
	s.unpowered = true
	s.mu.Unlock()
	r.camSync()
	r.needCapture()
	r.pic.Gen++
	for i, it := range r.pic.Items {
		if it != nil && !r.printed(i) {
			r.changed[i] = r.pic.Gen
		}
	}
}

// powerNext is how much of the sound the power lets through, 0 to 1, a
// sample on.
func (s *sound) powerNext() float32 {
	if s.unpowered {
		s.power = max(s.power-1./powerFade, 0)
	} else {
		s.power = min(s.power+1./powerFade, 1)
	}
	return float32(s.power)
}

// powerShare has the power let its share of the samples made through.
func (s *sound) powerShare(left, right []float32) {
	if !s.unpowered && s.power == 1 {
		return
	}
	for i := range left {
		k := s.powerNext()
		left[i] *= k
		right[i] *= k
	}
	if s.unpowered && s.power == 0 {
		s.powerCut()
	}
}

// powerUp gives the sound its power back, from silence.
func (s *sound) powerUp() {
	if !s.unpowered {
		return
	}
	if s.power > 0 {
		s.powerCut() // off for less than the fade, or with no speaker
	}
	s.unpowered, s.power = false, 0
	s.made = s.now()
}

// powerCut empties everything that sounds: what was ringing is not heard when
// the power comes back. The Looper keeps its layers and the Matrix its pads,
// which begin at the first step again.
func (s *sound) powerCut() {
	s.keys.silence()
	s.mat.synth.silence()
	m := &s.mat
	clear(m.voices)
	m.voices = m.voices[:0]
	m.step, m.until, m.col, m.columns, m.restarted = 0, 0, -1, 0, true
	s.drums.hits = nil
	s.games.blips, s.games.strings = nil, nil
	s.loop.loop.Stop(s.player.now())
	for i := range s.loop.layers {
		s.loop.layers[i].keys.silence()
		s.loop.layers[i].drums.hits = nil
	}
	if s.player.notes != nil {
		s.player.notes.Stop()
	}
	for _, way := range s.effects.ways {
		*way = *attractor.NewEffectsSound(sampleRate)
	}
	s.video.stop()
	s.songs.stop()
	s.stations.stop()
	s.tv.stop()
}

// modelOnSet has the model drawn or not, as MODEL's OFF and back do.
func (r *Rack) modelOnSet(on bool) error {
	r.mu.Lock()
	now, was := r.value(r.selector), r.modelWas
	if !on && now != "" {
		r.modelWas = now
	}
	r.mu.Unlock()
	if on == (now != "") || on && was == "" {
		return nil
	}
	if !on {
		was = ""
	}
	return r.Set(r.selector, was)
}

// sceneUnlit is a frame of the scene without power, as drawScene gives one.
func (r *Rack) sceneUnlit(w, h int, rec *sceneRecord) *rackpic.Image {
	s := &r.scene
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setShown(nil)
	s.last = time.Time{} // the time without power moves nothing
	if rec != nil {
		rec.used = true
		return nil
	}
	return &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
}

// silence drops every note, held or ringing, and the room's tail.
func (k *keyBank) silence() {
	k.voices, k.stolen = nil, nil
	clear(k.held)
	clear(k.arp.held)
	k.arp.next, k.arp.step = -1, 0
	k.touch.pedal.Forget()
	k.room = keysynth.NewRoomSound(sampleRate)
	k.stereo = newKeyStereo()
	k.tone = nil
	k.lines = outline.NewSound(sampleRate)
	k.edits++
}

// HandTakes reports whether a hand on control id does anything: without power
// only what is mechanical does, a switch and a knob with a pointer. Neither a
// button nor an encoder, whose place is only in its lamps, is. A program sets
// what it likes, as the settings of the rack are not lost with its power.
func (r *Rack) HandTakes(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.powered() || r.mechanical(id)
}

// mechanical reports whether control id stays where a hand puts it by itself.
// Called with r.mu held.
func (r *Rack) mechanical(id string) bool {
	i, ok := r.byID[id]
	if !ok || r.ctls[i].IsText || isPin(id) {
		return false
	}
	if r.ctls[i].IsSwitch {
		return !looper.Control(id) || strings.HasPrefix(id, looper.ControlMute)
	}
	_, ring := r.rings[id]
	_, pointed := r.ptrs[id]
	return pointed && !ring
}

// unpoweredTakes reports whether what a hand does at x, y does anything with
// the power off. Called with r.mu held.
func (r *Rack) unpoweredTakes(x, y float64, kind string) bool {
	if kind == "release" {
		return true
	}
	if m := r.handAt(x, y); m != "" {
		return kind == "wheel" && strings.HasPrefix(m, "stepknob")
	}
	word, rest, _ := strings.Cut(r.markAt(x, y), " ")
	switch word {
	case "set":
		id, _, _ := strings.Cut(rest, "=")
		return r.mechanical(id)
	case "pad", "tab", "clear", "drum", "btn", "key":
		return false
	}
	return r.mechanical(r.controlAt(x, y))
}

// panel is the picture as the panel is seen: unlit without power, and its modules where
// they stand.
func (r *Rack) panel() *rackpic.Picture {
	p := *r.pic
	p.Items = make([]*rackpic.Item, len(r.pic.Items))
	for i := range p.Items {
		p.Items[i] = r.seen(i)
	}
	p.Items = append(p.Items, r.stand.metal...)
	if r.stand.moved {
		p.H, p.Ctls = r.stand.height, make(map[string][4]float64, len(r.pic.Ctls))
		for id, b := range r.pic.Ctls {
			if at, on := r.stand.box(b); on {
				p.Ctls[id] = at
			}
		}
	}
	return &p
}
