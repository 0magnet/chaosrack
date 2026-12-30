package rackhost

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"sync"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/led"
	"github.com/0magnet/chaosrack/pkg/midicontrol"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The Console's MIDI switch: the keyboards and controllers of this machine play
// the Keys and the Drums and turn knobs, by the map the page has
// (pkg/midicontrol). What hears them is given by the program round the rack.

const midiSwitch = "midi-sw"

// MIDISource hears this machine's MIDI devices until stop, as midiport.Open does:
// take has each message, and gone is told when a player left with keys down.
type MIDISource func(take func(midicontrol.Message), gone func()) (stop func(), err error)

// MIDISourceSet has the MIDI switch open source. Without one it does nothing.
func (r *Rack) MIDISourceSet(source MIDISource) {
	r.mu.Lock()
	r.midi.source = source
	r.mu.Unlock()
}

// midiInput is the switch's, under r.mu.
type midiInput struct {
	source MIDISource
	stop   func()    // nil while it is off
	hand   *midiHand // what stop ends
}

// midiSet reads the switch: on, the devices are opened, or it goes back off and
// says why. Called with r.mu held.
func (r *Rack) midiSet() {
	if r.value(midiSwitch) != "1" {
		r.midiStop()
		return
	}
	m := &r.midi
	if m.source == nil || m.stop != nil {
		return
	}
	h := &midiHand{rack: r, on: true, wake: make(chan struct{}, 1), ended: make(chan struct{})}
	stop, err := m.source(h.take, h.gone)
	if err != nil {
		err = fmt.Errorf("MIDI: %w", err)
		r.switchOffQuiet(midiSwitch)
	} else {
		m.stop, m.hand = stop, h
		go h.turnsRun()
	}
	r.sound.mu.Lock()
	r.sound.midiErr, r.sound.midiOn = err, err == nil
	r.sound.mu.Unlock()
}

// midiStop lets go of the devices and of every key they held. Called with r.mu
// held.
func (r *Rack) midiStop() {
	m := &r.midi
	if m.stop == nil {
		return
	}
	m.stop()
	m.hand.end()
	m.stop, m.hand = nil, nil
	r.sound.mu.Lock()
	r.sound.midiOn = false
	r.sound.mu.Unlock()
}

// midiClose is midiStop as the rack is closed.
func (r *Rack) midiClose() {
	r.mu.Lock()
	r.midiStop()
	r.mu.Unlock()
}

// midiHand is the rack as a MIDI keyboard plays it (midicontrol.Rack). Notes take
// only the sound's lock, so that no picture being drawn delays one. Knobs need the
// rack's, and are turned by a goroutine of their own (turnsRun).
type midiHand struct {
	rack *Rack

	mu     sync.Mutex // taken before the sound's lock, never with r.mu wanted
	on     bool
	hand   midicontrol.Hand
	struck bool // a note was, and the speaker is to be told

	turnsMu sync.Mutex
	turns   []midiTurn
	wake    chan struct{}
	ended   chan struct{}
}

// midiTurn is something for the panel to do.
type midiTurn struct {
	what   midiTurnKind
	number int    // which knob, or the program
	value  int    // a controller's
	bend   string // BEND's
	press  string // the Looper's button
}

type midiTurnKind int

const (
	midiTurnView midiTurnKind = iota
	midiTurnModel
	midiTurnBend
	midiTurnPress
	midiTurnProgram
)

// take does what a message says.
func (h *midiHand) take(m midicontrol.Message) {
	h.mu.Lock()
	if h.on {
		h.hand.Take(m, h)
	}
	struck := h.struck
	h.struck = false
	h.mu.Unlock()
	if struck {
		h.rack.sound.tell()
	}
}

// gone lets go of the keys of a keyboard that is no longer there.
func (h *midiHand) gone() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.on {
		h.hand.Leave(h)
	}
}

// end is gone for good.
func (h *midiHand) end() {
	h.gone()
	h.mu.Lock()
	h.on = false
	h.mu.Unlock()
	close(h.ended)
}

// played has do play the Keys or the Drums, if there is power.
func (h *midiHand) played(do func(s *sound)) {
	s := h.rack.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.unpowered {
		return
	}
	s.touched, h.struck = true, true
	do(s)
}

// KeyStrike holds a key down. A note the pedal kept is struck again.
func (h *midiHand) KeyStrike(note, velocity int) {
	if note < keysynth.RangeLow || note > keysynth.RangeHigh {
		return
	}
	h.played(func(s *sound) {
		if s.keys.touch.pedal.Struck(note) {
			s.keys.up(note)
		}
		s.keys.downAt(note, 0, keysynth.VelocityGain(velocity))
	})
}

// KeyRelease lets a key go, or has the pedal keep it.
func (h *midiHand) KeyRelease(note int) {
	h.keys(func(k *keyBank) {
		_, held := k.held[note]
		if (held || k.arp.held[note] || k.hand.Holds(note)) && k.touch.pedal.Keeps(note) {
			return
		}
		k.up(note)
	})
}

// keys has do change the Keys.
func (h *midiHand) keys(do func(k *keyBank)) {
	s := h.rack.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	do(&s.keys)
}

// KeysRelease lets everything held go.
func (h *midiHand) KeysRelease() {
	h.keys(func(k *keyBank) {
		k.touch.pedal.Set(false)
		k.allUp()
	})
}

// Pedal puts the sustain pedal down or up.
func (h *midiHand) Pedal(down bool) {
	h.keys(func(k *keyBank) {
		for _, note := range k.touch.pedal.Set(down) {
			k.up(note)
		}
	})
}

// DrumStrike strikes a drum.
func (h *midiHand) DrumStrike(note, velocity int) {
	h.played(func(s *sound) { s.drumStruck(note, velocity, 0, true) })
}

// Pressure is how hard the keys are pressed.
func (h *midiHand) Pressure(share float64) { h.keys(func(k *keyBank) { k.touch.press = share }) }

// Bend has the notes follow the wheel at once, and BEND after them.
func (h *midiHand) Bend(semitones float64) {
	h.keys(func(k *keyBank) { k.p.Expression.Bend = semitones })
	h.later(midiTurn{what: midiTurnBend, bend: strconv.FormatFloat(semitones, 'f', 2, 64)})
}

// LooperPress presses a button of the Looper's.
func (h *midiHand) LooperPress(id string) { h.later(midiTurn{what: midiTurnPress, press: id}) }

// ViewTurn turns a knob of the view's.
func (h *midiHand) ViewTurn(i, value int) {
	h.later(midiTurn{what: midiTurnView, number: i, value: value})
}

// ModelTurn turns a knob of the model's.
func (h *midiHand) ModelTurn(i, value int) {
	h.later(midiTurn{what: midiTurnModel, number: i, value: value})
}

// Program goes to a flow.
func (h *midiHand) Program(number int) { h.later(midiTurn{what: midiTurnProgram, number: number}) }

// later has turnsRun do t. A knob still to be turned is turned to its newest place
// only, as a controller sends more of them than there are pictures.
func (h *midiHand) later(t midiTurn) {
	h.turnsMu.Lock()
	h.turns = turnAdded(h.turns, t)
	h.turnsMu.Unlock()
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

func turnAdded(turns []midiTurn, t midiTurn) []midiTurn {
	if t.what <= midiTurnBend {
		// Not past a button or a program, which come between.
		for i, was := range slices.Backward(turns) {
			if was.what > midiTurnBend {
				break
			}
			if was.what == t.what && was.number == t.number {
				turns[i] = t
				return turns
			}
		}
	}
	return append(turns, t)
}

// turnsRun does what later left, until the end.
func (h *midiHand) turnsRun() {
	for {
		select {
		case <-h.ended:
			return
		case <-h.wake:
		}
		h.turnsMu.Lock()
		turns := h.turns
		h.turns = nil
		h.turnsMu.Unlock()
		for _, t := range turns {
			h.rack.midiTurn(t)
		}
	}
}

// midiTurn does t, as a hand on the panel would.
func (r *Rack) midiTurn(t midiTurn) {
	switch t.what {
	case midiTurnView:
		if k, ok := attractor.MIDIViewKnob(t.number); ok {
			r.midiKnob(k, t.value)
		}
	case midiTurnModel:
		r.mu.Lock()
		model := r.panelModel()
		r.mu.Unlock()
		if k, ok := attractor.MIDIModelKnob(model, t.number); ok {
			r.midiKnob(k, t.value)
		}
	case midiTurnBend:
		_ = r.Set("syn-bend", t.bend) //nolint:errcheck // the rack's own
	case midiTurnPress:
		_ = r.Set(t.press, "1") //nolint:errcheck // the rack's own
	case midiTurnProgram:
		models := attractor.ModeKeys(attractor.ClassFlow3D, attractor.ClassFlow4D)
		if len(models) == 0 {
			return
		}
		next := models[t.number%len(models)]
		r.mu.Lock()
		model := r.panelModel()
		r.mu.Unlock()
		if next != model {
			_ = r.ModelSelect(next) //nolint:errcheck // one of the rack's own
		}
	}
}

// midiKnob turns k to a controller's value.
func (r *Rack) midiKnob(k attractor.MIDIKnob, value int) {
	r.mu.Lock()
	i, ok := r.byID[k.ID]
	var c racktui.Control
	if ok {
		c = r.ctls[i]
	}
	r.mu.Unlock()
	if ok {
		_ = r.Set(k.ID, steppedText(&c, k.At(value))) //nolint:errcheck // a number within its range
	}
}

// steppedText is v on the nearest of c's steps, as the page's sliders hold it.
func steppedText(c *racktui.Control, v float64) string {
	if c.Step <= 0 || c.Max <= c.Min {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	steps := min(math.Floor((v-c.Min)/c.Step+0.5), math.Floor((c.Max-c.Min)/c.Step+1e-6))
	digits := max(led.StepDecimals(float32(c.Step)), led.StepDecimals(float32(c.Min)))
	return strconv.FormatFloat(c.Min+max(steps, 0)*c.Step, 'f', digits, 64)
}
