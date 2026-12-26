package rackhost

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/flowdrum"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The Drums bay: General MIDI's percussion, each hit rendered once by
// pkg/drumkit and played back at its velocity, as the page plays the same
// samples from an AudioBuffer (drums_js.go). Its sound is the Mixer's DR
// column, with the Matrix's drum lanes.

// drumFade is how long a choked hit takes to stop: a closed hat cuts the
// open one, but not with a click.
const drumFade = sampleRate / 200

// maxDrumHits bounds the hits sounding at once; a roll past it drops the
// oldest.
const maxDrumHits = 128

// drumLitFor is how long a pad stays lit after its hit, in samples.
const drumLitFor = sampleRate / 8

// drumHit is one hit sounding.
type drumHit struct {
	note int
	buf  []float32
	gain float64
	wait int // samples before it starts
	n    int // samples since it started
	cut  int // samples into the hit at which a choke stops it, or -1
}

// drumBank is the Drums bay's sound.
type drumBank struct {
	// level is LEVEL as it is followed, and gains that at each sample being made.
	level keysynth.LevelGlide
	gains []float64
	p     drumkit.Params
	cache map[int][]float32 // each note's hit as the knobs are set
	hits  []drumHit
	edits int // counts the hits, for the picture
	// struck hears every hit, wait samples from now.
	struck func(note, wait int)
	flow   flowdrum.Drummer
}

func newDrumBank() drumBank {
	return drumBank{p: drumkit.Default(), cache: map[int][]float32{}}
}

// hit strikes note at MIDI velocity vel, wait samples from now. It reports
// whether the kit has the note.
func (d *drumBank) hit(note, vel, wait int) bool {
	buf, ok := d.cache[note]
	if !ok {
		buf = drumkit.Render(note, d.p, sampleRate)
		if buf == nil {
			return false
		}
		d.cache[note] = buf
	}
	for _, c := range drumkit.Chokes(note) {
		for i := range d.hits {
			h := &d.hits[i]
			if h.note != c {
				continue
			}
			// Cut where this hit lands, counted in that hit's own samples.
			if at := h.n + wait - h.wait; at >= 0 && (h.cut < 0 || at < h.cut) {
				h.cut = at
			}
		}
	}
	if len(d.hits) >= maxDrumHits {
		d.hits = append(d.hits[:0], d.hits[1:]...)
	}
	d.hits = append(d.hits, drumHit{note: note, buf: buf, gain: drumkit.VelocityGain(vel), wait: wait, cut: -1})
	d.edits++
	if d.struck != nil {
		d.struck(note, wait)
	}
	return true
}

// drumFlow has the model's flow, if it is one, strike the Drums in the next n
// samples. Called with the sound's lock held.
func (s *sound) drumFlow(n int) {
	d := &s.drums
	if !d.flow.On() {
		return
	}
	s.model.params.Use(func() {
		sys, ok := dynamics.FlowSteered4(s.model.want, nil)
		if !ok {
			d.flow.Rest()
			return
		}
		for _, h := range d.flow.Play(s.model.want, sys, float64(n)/sampleRate) {
			d.hit(h.Note, h.Velocity, int(math.Round(h.At*sampleRate)))
		}
	})
}

// retune is a knob turned: every hit is rendered again when next struck.
func (d *drumBank) retune() { clear(d.cache) }

// render adds n samples of every hit into out, at the level, and lets go of
// the ones that have rung out.
func (d *drumBank) render(out []float32, n int) {
	clear(out[:n])
	d.gains = grown(d.gains, n)
	for j := range d.gains {
		d.gains[j] = d.level.Next(d.p.Level, levelShare) * drumkit.Headroom
	}
	live := d.hits[:0]
	for _, h := range d.hits {
		j := 0
		for ; j < n && h.wait > 0; j++ {
			h.wait--
		}
		for ; j < n && h.n < len(h.buf); j++ {
			x := float64(h.buf[h.n]) * h.gain
			if h.cut >= 0 && h.n >= h.cut {
				k := h.n - h.cut
				if k >= drumFade {
					h.n = len(h.buf)
					break
				}
				x *= 1 - float64(k)/drumFade
			}
			out[j] += float32(d.gains[j] * x)
			h.n++
		}
		if h.n < len(h.buf) {
			live = append(live, h)
		}
	}
	d.hits = live
}

// lit is every note struck within the last drumLitFor samples.
func (d *drumBank) lit() map[int]bool {
	out := map[int]bool{}
	for _, h := range d.hits {
		if h.wait == 0 && h.n < drumLitFor {
			out[h.note] = true
		}
	}
	return out
}

// isDrumControl reports whether id is one of the Drums bay's knobs.
func isDrumControl(id string) bool { return strings.HasPrefix(id, "drm-") }

// drumSet reads one of the Drums bay's knobs. Called with r.mu and the
// sound's lock held.
func (r *Rack) drumSet(id string) {
	d := &r.sound.drums
	if id == drumkit.FlowID {
		d.flow.Rate = r.number(id)
		return
	}
	f := d.p.Field(id)
	if f == nil {
		return
	}
	v := r.number(id)
	if id == drumkit.LevelID {
		v /= 100
	}
	*f = v
	if id != drumkit.LevelID {
		d.retune()
	}
}

// DrumHit strikes General MIDI percussion note at velocity vel (1..127) on
// the Drums, as a pad, the keypad or channel 10 does.
func (r *Rack) DrumHit(note, vel int) error {
	if !r.poweredNow() {
		return errUnpowered
	}
	s := r.sound
	s.mu.Lock()
	s.touched = true
	ok := s.drumStruck(note, min(max(vel, 1), 127), 0, true)
	s.mu.Unlock()
	s.tell()
	if !ok {
		return fmt.Errorf("no drum on note %d", note)
	}
	return nil
}

// The pads' looks: lit as the page lights a struck pad (panel.css .drm-pad.hit).
const drumPadLit = 0xe0a030

// drumsPic is where the pads are in the picture and which are lit.
type drumsPic struct {
	item  map[int]int // note → its pad's item
	base  map[int]rackpic.Item
	shown map[int]bool
}

// findDrums finds the pads, marked "drum N", among the items outside the
// bank.
func (r *Rack) findDrums() {
	dp := &r.drumPads
	dp.item, dp.base, dp.shown = map[int]int{}, map[int]rackpic.Item{}, map[int]bool{}
	for i, it := range r.pic.Items[:r.outside] {
		if it == nil {
			continue
		}
		if s, ok := strings.CutPrefix(it.Mark, "drum "); ok {
			if n, err := strconv.Atoi(s); err == nil {
				dp.item[n] = i
				dp.base[n] = *it
			}
		}
	}
}

// showDrums lights the pads struck a moment ago. Called with r.mu held.
func (r *Rack) showDrums() {
	dp := &r.drumPads
	if len(dp.item) == 0 {
		return
	}
	s := r.sound
	s.mu.Lock()
	lit := s.drums.lit()
	s.mu.Unlock()
	for n, i := range dp.item {
		if lit[n] == dp.shown[n] {
			continue
		}
		it := dp.base[n]
		if lit[n] {
			c := drumPadLit
			it.Fill, it.Gradient = &c, nil
			dp.shown[n] = true
		} else {
			delete(dp.shown, n)
		}
		r.setItem(i, &it)
	}
}

// drumPress is a pad pressed. Called with r.mu held.
func (r *Rack) drumPress(f []string) bool {
	if len(f) != 2 {
		return false
	}
	n, err := strconv.Atoi(f[1])
	if err != nil {
		return false
	}
	s := r.sound
	s.mu.Lock()
	s.touched = true
	ok := s.drumStruck(n, drumkit.KeypadVelocity, 0, true)
	s.mu.Unlock()
	return ok
}

// KeypadPlay plays the Drums from the numeric keypad, by the key's
// KeyboardEvent.code (drumkit.Keypad). It reports whether the key is a
// drum's.
func (r *Rack) KeypadPlay(code string) bool {
	n, ok := drumkit.KeypadNote(code)
	if !ok {
		return false
	}
	return r.DrumHit(n, drumkit.KeypadVelocity) == nil
}
