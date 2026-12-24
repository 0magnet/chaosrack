//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/rackspec"
	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// The Keys module: a playable polyphonic keyboard — the first slice of the
// modular-synth direction. A Window-group switch (Keys) shows a module whose
// left column is two standard cells (level knob, out/voice knob) and whose
// body is the whole piano, 88 keys from A0 to C8, across the rest of the
// row. Keys play with
// the mouse (click, or hold and glissando), touch, or the computer keyboard
// using the classic two-row tracker map (Z row = lower octave, Q row =
// upper); the mapped keys carry small letter labels. Each held note is a voice
// (keysvoice_js.go): an instrument — piano, electric piano, harpsichord,
// organ — or one of the generators' waveforms, through a master gain +
// stereo panner on the shared audio context, with the same out-cell routing
// (off / L / R / L+R) as the Gen oscillators, so the module reads as one of
// them.

// noteNames spells midi pitch classes for tooltips (shared with the
// Tonematrix module's row labels).
var noteNames = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// keyboard is the Keys module: its voices, its audio graph and the key being
// held.
type keyboard struct {
	voicePool
	room      synthRoom
	stereo    keysStereo
	tone      keysTone
	arp       keyArp
	pedal     keyPedal
	hand      harmony.ChordHand // the chords held (figurehand_js.go)
	on        bool
	ctx       js.Value          // shared ctx while the lease is held
	voices    map[int]*keyVoice // held midi note → its voice (keysvoice_js.go)
	strikes   StrikeLog
	keyEls    map[int]js.Value // midi note → key element (highlight)
	anchor    int              // midi note the Z row's C lands on
	mouseNote int              // note held by the current mouse drag
	touchNote int              // note held by the current touch (glissando)
	// Where and when the drag or touch was last seen, for the glide between
	// that and the next event (glide).
	lastX, lastY, lastT float64
	// Made once and shared by every note: the organ's waveform, and the
	// burst of noise that is the piano's hammer.
	organWave, hammerBuf js.Value
	// timed are the notes a song, an agent or a glissando sounds, each from
	// and to an audio time, for what the keys hold (sounding).
	timed []keyTimed
}

var keys = keyboard{
	voicePool: voicePool{sourcesMost: keysSourcesMost},
	voices:    map[int]*keyVoice{},
	keyEls:    map[int]js.Value{},
	mouseNote: -1,
	touchNote: -1,
}

// keysRange returns the keybed's midi range: the whole piano, A0..C8. It was
// a range knob, from 13 keys up; with a bay to itself the bed has room for
// all of them, and a knob that took keys away was only a way to have fewer.
func keysRange() (lo, hi int) {
	return keysynth.RangeLow, keysynth.RangeHigh
}

// rowRestWidth is the CSS width of what fills a module's row beside its knob
// columns: every slot of the row but the taken ones, less the filler's own
// margins and two millimeters of play, so rounding cannot tip the module
// into a slot more than the row has: the Matrix grid and the drum pads.
func rowRestWidth(taken int) string {
	n := racksurface.UnitCapacity() - taken
	px := float64(n)*moduleSlot - 12 - 2*rackspec.PxPerMM
	return "calc(" + strconv.FormatFloat(px, 'f', 1, 64) + "px * var(--kscale,1) + " + strconv.FormatFloat(float64(n-1)*moduleGap, 'f', 1, 64) + "px)"
}

func keysIsBlack(midi int) bool {
	switch midi % 12 {
	case 1, 3, 6, 8, 10:
		return true
	}
	return false
}

// buildKeysBed (re)renders the keybed for the current range: white keys as
// a flex row, black keys absolutely positioned on their white-key
// boundaries, letter labels on the computer-keyboard-mapped span. The bed is
// as wide as the row of knobs over it.
func (k *keyboard) buildKeysBed() {
	bed := dom.Doc.Call("getElementById", "keys-bed")
	if !bed.Truthy() {
		return
	}
	k.allOff()
	bed.Set("innerHTML", "")
	k.keyEls = map[int]js.Value{}
	lo, hi := keysRange()

	k.anchor = keysynth.TrackerAnchor(lo, hi)

	whitesTotal := 0
	for m := lo; m <= hi; m++ {
		if !keysIsBlack(m) {
			whitesTotal++
		}
	}

	whites := dom.Doc.Call("createElement", "span")
	whites.Set("className", "pk-whites")
	blacks := dom.Doc.Call("createElement", "span")
	blacks.Set("className", "pk-blacks")
	blackW := 62.0 / float64(whitesTotal) // % of bed width, ~0.62 white keys

	whitesBefore := 0
	for m := lo; m <= hi; m++ {
		midi := m
		el := dom.Doc.Call("createElement", "span")
		name := noteNames[midi%12] + strconv.Itoa(midi/12-1)
		el.Set("title", docf("keys-key", "name", name))
		if keysIsBlack(midi) {
			el.Set("className", "pk-key pk-black")
			center := float64(whitesBefore) / float64(whitesTotal) * 100
			el.Get("style").Set("left", strconv.FormatFloat(center-blackW/2, 'f', 3, 64)+"%")
			el.Get("style").Set("width", strconv.FormatFloat(blackW, 'f', 3, 64)+"%")
			blacks.Call("appendChild", el)
		} else {
			el.Set("className", "pk-key pk-white")
			whites.Call("appendChild", el)
			whitesBefore++
		}
		// Letter label where the computer keyboard lands (Q row wins on the
		// overlap so every label is a distinct physical key).
		if off := midi - k.anchor; off >= 0 {
			lab := ""
			if off >= 12 && off-12 < len(keysynth.TrackerKeysHigh) {
				lab = keysynth.TrackerKeysHigh[off-12]
			} else if off < 12 {
				lab = keysynth.TrackerKeysLow[off]
			}
			if lab != "" {
				sp := dom.Doc.Call("createElement", "span")
				sp.Set("className", "pk-kb")
				sp.Set("textContent", lab)
				el.Call("appendChild", sp)
			}
		}
		k.keyEls[midi] = el
		el.Call("setAttribute", "data-midi", strconv.Itoa(midi))

		dom.On(el, "mousedown", func(this js.Value, a []js.Value) any {
			e := a[0]
			e.Call("preventDefault")
			e.Call("stopPropagation")
			keyboardTake()
			k.mouseNote = midi
			k.markDrag(e)
			k.noteOnAt(midi, 0, hand.down(el, e))
			return nil
		})
		dom.On(el, "touchstart", func(this js.Value, a []js.Value) any {
			a[0].Call("preventDefault")
			keyboardTake()
			k.touchNote = midi
			k.markDrag(a[0].Get("touches").Index(0))
			k.noteOnAt(midi, 0, hand.down(el, a[0].Get("touches").Index(0)))
			return nil
		})
		for _, ev := range []string{"touchend", "touchcancel"} {
			dom.On(el, ev, func(this js.Value, a []js.Value) any {
				// The touch may have slid to another key (glissando below) —
				// release whichever note the finger ended on, and the origin.
				k.noteOff(midi)
				if k.touchNote >= 0 && k.touchNote != midi {
					k.noteOff(k.touchNote)
				}
				k.touchNote = -1
				hand.pressSet(0)
				return nil
			})
		}
	}
	bed.Call("appendChild", whites)
	bed.Call("appendChild", blacks)
	// Glissando, by the bed rather than by each key: a key only hears about
	// the pointer when it lands on it, and a fast drag lands on few of the
	// keys it crosses (glide). Mouse only while a drag is in progress with the
	// button still down (buttons==0 heals a mouseup we never saw); touchmove
	// keeps targeting the starting key, so the finger is tracked the same way.
	dom.On(bed, "mousemove", func(this js.Value, a []js.Value) any {
		e := a[0]
		if k.mouseNote < 0 {
			return nil
		}
		if int(e.Get("buttons").Float())&1 == 0 {
			k.noteOff(k.mouseNote)
			k.mouseNote = -1
			return nil
		}
		k.glide(e.Get("clientX").Float(), e.Get("clientY").Float(), &k.mouseNote)
		hand.pulled(k.keyEls[k.mouseNote], e)
		return nil
	})
	dom.On(bed, "touchmove", func(this js.Value, a []js.Value) any {
		e := a[0]
		e.Call("preventDefault")
		if k.touchNote < 0 {
			return nil
		}
		t := e.Get("touches").Index(0)
		k.glide(t.Get("clientX").Float(), t.Get("clientY").Float(), &k.touchNote)
		hand.pulled(k.keyEls[k.touchNote], t)
		return nil
	})
}

// ── Voice engine ─────────────────────────────────────────────────────────

// ensureGraph acquires the shared context (we're inside a user gesture:
// a key click or keydown) and lazily builds the master gain into the Mixer.
func (k *keyboard) ensureGraph() js.Value {
	ctx := acquireAudioCtx("keys")
	if !ctx.Truthy() {
		return js.Undefined()
	}
	if !k.master.Truthy() {
		k.master = ctx.Call("createGain")
		mixEnsure(ctx)
		in := k.stereo.connect(ctx, mixIn("ky"))
		k.tone.join(ctx, k.master, in, &k.room, 0) // updateRouting has the level
	}
	k.ctx = ctx
	k.updateRouting()
	return ctx
}

// keysHeadroom is the Keys' gain at full level, which leaves room for chords.
const keysHeadroom = 0.25

// levelKnob is LVL, from 0 to 1.
func (k *keyboard) levelKnob() float64 {
	return fgFloat(dom.Doc.Call("getElementById", "keys-lvl")) / 100
}

// updateRouting pushes the level knob into the master gain; where it goes is
// the Mixer's.
func (k *keyboard) updateRouting() {
	feed.update()
	if !k.master.Truthy() {
		return
	}
	lvl := k.levelKnob()
	gainSet(k.master, lvl*keysHeadroom) // headroom for chords
	k.tone.levelSet(lvl * keysHeadroom)
	for _, bus := range mixSpread.bus {
		if bus.Truthy() {
			gainSet(bus, lvl*keysHeadroom)
		}
	}
}

// soundOn holds note midi from audio time t0, or now if that is earlier, at
// level, until soundOff.
func (k *keyboard) soundOn(midi int, t0, level float64) {
	if _, held := k.voices[midi]; held {
		return
	}
	if el, ok := k.keyEls[midi]; ok {
		el.Get("classList").Call("add", "held")
	}
	firstMinute.keyLit(midi, true)
	ctx := k.ensureGraph()
	if !ctx.Truthy() {
		return
	}
	if synth.Arp.On() {
		k.arpHold(midi)
		return
	}
	t0 = max(t0, ctx.Get("currentTime").Float())
	k.voices[midi] = k.strike(ctx, midi, t0, level)
	k.strikes.Add(midi)
	loops.heard(midi, t0, level)
}

// passLitWhite and passLitBlack are a held key's look (panel.css .held), for
// the moment a passing note sounds.
var (
	passLitWhite = map[string]any{"background": "linear-gradient(#c8ffe2,#5fd894)", "boxShadow": "inset 0 -4px 6px #2a9a5c,inset 0 0 5px #e8fff2"}
	passLitBlack = map[string]any{"background": "linear-gradient(#2f9a5e,#0b3a20)", "boxShadow": "0 2px 3px #000,inset 0 0 5px #4be08c"}
)

// passNote sounds a key the drag went over on its way to the one it is on:
// started at t0 and released after dur, on the audio clock, with the key lit
// for as long. Not a held voice — nothing lets go of it but its own release.
func (k *keyboard) passNote(midi int, t0, dur, level float64) {
	ctx := k.ensureGraph()
	if !ctx.Truthy() {
		return
	}
	k.strike(ctx, midi, t0, level).release(t0+dur, false)
	k.strikes.Add(midi)
	k.timedAdd(midi, t0, dur)
	loops.passed(midi, t0, dur, level)
	// Lit by the Web Animations API, on the note's own schedule, rather than
	// by a timer per key: nothing on the Go side to call back and free.
	if el, ok := k.keyEls[midi]; ok {
		lit := passLitWhite
		if keysIsBlack(midi) {
			lit = passLitBlack
		}
		lead := (t0 - ctx.Get("currentTime").Float()) * 1000
		el.Call("animate", js.ValueOf([]any{lit, lit}), js.ValueOf(map[string]any{
			"delay": max(lead, 0), "duration": max(dur*1000, 60),
		}))
	}
}

// glide moves a drag's note to the key under (x, y), sounding every key on
// the straight line from where the pointer was last seen.
//
// One key per event was what played. A pointer moving faster than a key per
// frame crosses several between two events, and only the one it landed on
// ever heard about it: drag fast and the run skipped keys. So the line is
// walked a few pixels at a time, every key on it is collected in order, and
// the ones before the last are played as passing notes spread across the time
// since the last event — a run, not a chord, at the speed the hand went.
func (k *keyboard) glide(x, y float64, note *int) {
	now := js.Global().Get("performance").Call("now").Float() / 1000
	x0, y0, dt := k.lastX, k.lastY, now-k.lastT
	k.lastX, k.lastY, k.lastT = x, y, now
	path := keysynth.GlidePath(x0, y0, x, y, *note, k.midiAt)
	if len(path) == 0 {
		return
	}
	last := path[len(path)-1]
	if *note >= 0 {
		k.noteOff(*note)
	}
	*note = last
	passing := path[:len(path)-1]
	ctx := k.ensureGraph()
	if len(passing) == 0 || !ctx.Truthy() || synth.Arp.On() || keyChord().Notes > 0 {
		k.noteOnAt(last, 0, hand.level)
		return
	}
	per := keysynth.GlideSpan(dt) / float64(len(path))
	t := ctx.Get("currentTime").Float()
	for i, m := range passing {
		k.passNote(m, t+float64(i)*per, per, hand.level)
	}
	// The key it lands on is heard after the run, not under it: struck at
	// the end of the run, on the audio clock.
	k.noteOnAt(last, t+float64(len(passing))*per, hand.level)
}

// markDrag records where a drag or touch began, which is where the first
// glide is walked from.
func (k *keyboard) markDrag(p js.Value) {
	k.lastX, k.lastY = p.Get("clientX").Float(), p.Get("clientY").Float()
	k.lastT = js.Global().Get("performance").Call("now").Float() / 1000
}

// midiAt is the key under a point on the page.
func (k *keyboard) midiAt(x, y float64) (int, bool) {
	el := dom.Doc.Call("elementFromPoint", x, y)
	if !el.Truthy() {
		return 0, false
	}
	if !el.Call("hasAttribute", "data-midi").Bool() {
		el = el.Call("closest", "[data-midi]")
		if !el.Truthy() {
			return 0, false
		}
	}
	m, err := strconv.Atoi(el.Call("getAttribute", "data-midi").String())
	return m, err == nil
}

func (k *keyboard) soundOff(midi int) {
	if el, ok := k.keyEls[midi]; ok {
		el.Get("classList").Call("remove", "held")
	}
	firstMinute.keyLit(midi, false)
	k.arpDrop(midi)
	v, held := k.voices[midi]
	if !held {
		return
	}
	delete(k.voices, midi)
	now := k.ctx.Get("currentTime").Float()
	v.release(now, true)
	loops.letGo(midi, now)

}

func (k *keyboard) allOff() {
	for m := range k.voices {
		k.soundOff(m)
	}
	for m := range k.arp.held {
		k.soundOff(m)
	}
	k.hand.Clear()
	clear(k.pedal.kept)
	k.mouseNote = -1
}

// keyNote is the note a keydown plays, and whether it plays one: a tracker
// key, not a repeat, with no Ctrl, Alt or Meta, not on the numeric keypad
// (the Drums'), not one Pong is playing with, and not typed into text
// (keyTargetTakesText).
func (k *keyboard) keyNote(e js.Value) (int, bool) {
	if !k.on || e.Get("repeat").Bool() ||
		e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool() || e.Get("altKey").Bool() ||
		keypadCode(e) || keyTargetTakesText(e.Get("target")) {
		return 0, false
	}
	key := strings.ToLower(e.Get("key").String())
	if pongTakesKey(key) {
		return 0, false
	}
	return keysynth.TrackerNote(key)
}

// keyTargetTakesText reports whether a key sent to t is text: t is an input,
// a select, a textarea or editable. The instrument's terminal is the
// exception while its panel runs and takes no text (instrumentPlays).
func keyTargetTakesText(t js.Value) bool {
	if !t.Truthy() {
		return false
	}
	switch strings.ToLower(t.Get("tagName").String()) {
	case "input", "select":
		return true
	case "textarea":
		return !instrumentPlays(t)
	}
	return t.Get("isContentEditable").Truthy()
}

// keyboardTake gives the computer keyboard to the Keys as a piano key is
// pressed. The press keeps the focus where it was, so a text field clicked
// earlier went on taking the letters.
func keyboardTake() {
	el := dom.Doc.Get("activeElement")
	if !keyTargetTakesText(el) {
		return
	}
	el.Call("blur")
	if !instrumentRunning || instrumentTextTaking {
		return
	}
	if ta := dom.Doc.Call("querySelector", "#instrument textarea.xterm-helper-textarea"); ta.Truthy() {
		ta.Call("focus", map[string]any{"preventScroll": true})
	}
}

// instrumentPlays reports whether t is the instrument's terminal with its
// panel running and taking no text. Its letters are the rack's to play
// then, as on the native rack (rackcanvas Key), and Alt reaches the panel's.
func instrumentPlays(t js.Value) bool {
	return instrumentRunning && !instrumentTextTaking &&
		t.Get("classList").Truthy() && t.Get("classList").Call("contains", "xterm-helper-textarea").Bool() &&
		t.Call("closest", "#instrument").Truthy()
}

// keyCapture hears keydown and keyup on the document in the capture phase,
// for the life of the page.
func keyCapture(down, up func(e js.Value)) {
	capture := map[string]any{"capture": true}
	dom.Doc.Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, a []js.Value) any {
		down(a[0])
		return nil
	}), capture)
	dom.Doc.Call("addEventListener", "keyup", js.FuncOf(func(_ js.Value, a []js.Value) any {
		up(a[0])
		return nil
	}), capture)
}

// ── Wiring ───────────────────────────────────────────────────────────────

// wireKeysModule builds the Synth bay, renders the keybed, and installs the
// global play listeners. Called once from Run.
func (k *keyboard) wireKeysModule() {
	// What the keyboard sounds like, how loud and where: the Synth bay above
	// it (synth_js.go), built before the keys so its knobs are there to play.
	buildSynthBay()

	// Always in the rack. The Console's module switches are gone, so there is
	// no state in which this module is absent, and the flag that used to mean
	// "switched in" is simply true. It is SET rather than the module's setter
	// being called: the setter is the switch's behavior — it opens an audio
	// graph and takes a context lease — and booting must not do that. What
	// the module DOES is its own transport control.
	k.on = true

	// Computer keyboard: two tracker rows anchored near the range's middle
	// C (keyNote). In the capture phase, ahead of the instrument's terminal,
	// which takes the keyboard at boot and stops every key it is sent.
	keyCapture(func(e js.Value) {
		if midi, ok := k.keyNote(e); ok {
			e.Call("preventDefault")
			if instrumentPlays(e.Get("target")) {
				e.Call("stopPropagation") // or the panel reads it as a command
			}
			k.noteOn(midi)
		}
	}, func(e js.Value) {
		if midi, ok := keysynth.TrackerNote(strings.ToLower(e.Get("key").String())); ok && !keypadCode(e) {
			k.noteOff(midi)
		}
	})
	// Release the mouse-drag note anywhere; silence everything on tab blur
	// so no note can stick when focus leaves.
	dom.On(dom.Doc, "mouseup", func(this js.Value, a []js.Value) any {
		if k.mouseNote >= 0 {
			k.noteOff(k.mouseNote)
			k.mouseNote = -1
			hand.pressSet(0)
		}
		return nil
	})
	dom.On(js.Global(), "blur", func(this js.Value, a []js.Value) any {
		k.allOff()
		return nil
	})

	k.buildKeysBed()
}

// keyTimed is a note sounding from one audio time to another.
type keyTimed struct {
	midi     int
	from, to float64
}

// timedAdd keeps a note sounded for a time, and lets go of the ones over.
func (k *keyboard) timedAdd(midi int, t0, dur float64) {
	now := t0
	if k.ctx.Truthy() {
		now = k.ctx.Get("currentTime").Float()
	}
	kept := k.timed[:0]
	for _, n := range k.timed {
		if n.to > now {
			kept = append(kept, n)
		}
	}
	kept = append(kept, keyTimed{midi, t0, t0 + dur})
	k.timed = kept
}

// sounding is every key sounding now as if pressed: held, or a note of a
// song or an agent's between its start and its end.
func (k *keyboard) sounding() []int {
	var out []int
	for m := range k.voices {
		out = append(out, m)
	}
	if len(k.timed) > 0 && k.ctx.Truthy() {
		now := k.ctx.Get("currentTime").Float()
		for _, n := range k.timed {
			if n.from <= now && now < n.to {
				out = append(out, n.midi)
			}
		}
	}
	return out
}
