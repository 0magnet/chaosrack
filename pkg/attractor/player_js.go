//go:build js && wasm && !canvasonly

package attractor

// The Player: a Standard MIDI File played on the Keys and the Drums,
// channel 10 on the Drums and every other channel on the Keys. A file comes
// dropped on the page, from LOAD's file picker, from a link (when small),
// or from an agent (window.rackmidi, rackctl). pkg/notesched hands out the
// notes due in the next LOOKAHEAD of AudioContext.currentTime every TICK,
// and each is started at its own time on the audio clock: the timer only
// has to come round before the lookahead runs out, never on the beat.

import (
	"encoding/base64"
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/smf"
)

// How far ahead the Player schedules, and how often it looks, in seconds.
const (
	playerLookahead = 0.15
	playerTick      = 0.025

	// playerStartAhead is how far ahead of now a start is placed, so the
	// first notes are scheduled on time rather than late at the first tick.
	playerStartAhead = 0.05
)

// playerLinkMax is the largest file a link carries: past it, a link would
// be longer than a browser keeps.
const playerLinkMax = 1024

// midiPlayer is the song loaded, the notes an agent sent, and the timer
// that schedules them.
type midiPlayer struct {
	song, notes *notesched.Transport
	name        string
	data        []byte // the file, for the link
	timer       js.Value
	tickFn      js.Func
	pos         js.Value // the position display
	picker      js.Value // LOAD's file picker
	// whole is the voices of the phrase of notes handed out whole.
	whole []playerVoice
}

var player midiPlayer

// clock is the audio clock, acquiring the context (inside a gesture or not:
// a context made without one waits to resume until there is one).
func (p *midiPlayer) clock() (float64, bool) {
	ctx := acquireAudioCtx("player")
	if !ctx.Truthy() {
		return 0, false
	}
	keys.ensureGraph()
	drums.ensureGraph()
	return ctx.Get("currentTime").Float(), true
}

// load reads a file into the Player, stopped at its start.
func (p *midiPlayer) load(name string, data []byte) (float64, error) {
	f, err := smf.Parse(data)
	if err != nil {
		return 0, err
	}
	s := f.Song()
	ns := make([]notesched.Note, len(s.Notes))
	for i, n := range s.Notes {
		ns[i] = notesched.Note{Start: n.Start, Dur: n.Dur, Channel: n.Channel, Key: n.Key, Velocity: n.Velocity}
	}
	if p.song != nil {
		p.song.Stop()
	}
	t := notesched.New(ns, s.Length)
	t.LoopSet(checkedOn("mp-loop"))
	t.ScaleSet(fgFloat(dom.Doc.Call("getElementById", "mp-rate"))/100, 0)
	p.song, p.name, p.data = t, name, data
	setSwitch("mp-play", false)
	p.show(0)
	if p.pos.Truthy() {
		p.pos.Set("title", name)
	}
	perma.syncPermalinkNow()
	return t.Length(), nil
}

// play loads a file and plays it from the start.
func (p *midiPlayer) play(name string, data []byte) (float64, error) {
	n, err := p.load(name, data)
	if err != nil {
		return 0, err
	}
	setSwitch("mp-play", true)
	return n, nil
}

// start runs the song from where it is, as the Play switch does.
func (p *midiPlayer) start() {
	now, ok := p.clock()
	if !ok || p.song == nil {
		setSwitch("mp-play", false)
		return
	}
	p.song.Play(now + playerStartAhead)
	p.run()
	p.tick()
}

// halt stops the song and the notes sent, back at the start.
func (p *midiPlayer) halt() {
	if p.song != nil {
		p.song.Stop()
	}
	if p.notes != nil {
		p.notes.Stop()
	}
	if sharedAudioCtx.Truthy() {
		p.wholeCancel(sharedAudioCtx.Get("currentTime").Float())
	}
	setSwitch("mp-play", false)
	p.show(0)
}

// playNotes plays notes, their times from now, over the song, and reports
// whether the page has audio to play them on.
func (p *midiPlayer) playNotes(ns []notesched.Note) bool {
	now, ok := p.clock()
	if !ok {
		return false
	}
	p.notesStart(ns, now+playerStartAhead)
	return true
}

// playerWholeMax is the longest a phrase of notes sent is that is handed to
// the audio clock whole, every note at once with its own start and stop:
// then nothing the page's thread does can make a note late. Longer, the
// notes are handed out a lookahead at a time, as a song's are.
const playerWholeMax = 20.0

// notesStart plays notes from audio clock time at, in place of the notes
// sent before that have not yet started.
func (p *midiPlayer) notesStart(ns []notesched.Note, at float64) {
	now := sharedAudioCtx.Get("currentTime").Float()
	p.wholeCancel(now)
	p.notes = notesched.New(ns, 0)
	p.notes.Play(at)
	if p.notes.Length() <= playerWholeMax {
		for _, d := range p.notes.Due(math.Inf(1)) {
			if v := p.dueStart(d, now); v.Truthy() {
				p.whole = append(p.whole, playerVoice{start: max(d.At, now), keys: v.keys, drum: v.drum})
			}
		}
		return
	}
	p.run()
	p.tick() // the first of them now, not a tick from now
}

// playerVoice is a voice started by a phrase handed out whole: the Keys'
// voice or the Drums' source, and when it starts.
type playerVoice struct {
	start float64
	keys  *keyVoice
	drum  js.Value
}

// Truthy reports whether a voice was started.
func (v playerVoice) Truthy() bool { return v.keys != nil || v.drum.Truthy() }

// wholeCancel silences the voices of the phrase handed out whole that have
// not started by audio time now; those sounding ring on.
func (p *midiPlayer) wholeCancel(now float64) {
	for _, v := range p.whole {
		if v.start <= now {
			continue
		}
		if v.keys != nil {
			v.keys.steal(now)
		}
		if v.drum.Truthy() {
			v.drum.Call("stop", now)
		}
	}
	p.whole = nil
}

// dueStart starts the note d, due at d.At, at that time or now if that has
// passed, on the Keys or the Drums, and logs the voice for an observation.
func (p *midiPlayer) dueStart(d notesched.Due, now float64) playerVoice {
	t := max(d.At, now)
	if d.Channel == notesched.DrumChannel {
		src, ok := drums.strike(d.Key, d.Velocity, t)
		why := ""
		if !ok {
			why = "the kit has no sound for note " + strconv.Itoa(d.Key)
		}
		observeVoiceLogged(d, t, ok, why)
		return playerVoice{start: t, drum: src}
	}
	v := keys.playNote(d.Key, d.Velocity, t, d.Dur)
	why := ""
	if v == nil {
		why = "out of the keys' range"
	}
	observeVoiceLogged(d, t, v != nil, why)
	return playerVoice{start: t, keys: v}
}

// run starts the timer, if it is not running.
func (p *midiPlayer) run() {
	if p.timer.Truthy() {
		return
	}
	if p.tickFn.IsUndefined() {
		p.tickFn = dom.FuncOf(func(js.Value, []js.Value) any {
			p.tick()
			return nil
		})
	}
	p.timer = js.Global().Call("setInterval", p.tickFn, playerTick*1000)
}

// tick schedules what is due in the lookahead, shows where the song is,
// and stops the timer once nothing plays.
func (p *midiPlayer) tick() {
	ctx := sharedAudioCtx
	if !ctx.Truthy() {
		return
	}
	now := ctx.Get("currentTime").Float()
	for _, t := range []*notesched.Transport{p.song, p.notes} {
		if t == nil {
			continue
		}
		for _, d := range t.Due(now + playerLookahead) {
			p.dueStart(d, now)
		}
	}
	if p.song != nil {
		p.show(p.song.Position(now))
		if !p.song.Playing() && checkedOn("mp-play") {
			setSwitch("mp-play", false)
		}
	}
	if (p.song == nil || !p.song.Playing()) && (p.notes == nil || !p.notes.Playing()) && p.timer.Truthy() {
		js.Global().Call("clearInterval", p.timer)
		p.timer = js.Undefined()
	}
}

// show writes the position on the display.
func (p *midiPlayer) show(sec float64) {
	if p.pos.Truthy() {
		p.pos.Set("textContent", notesched.Clock(sec))
	}
}

// playNote sounds midi at MIDI velocity vel from audio time t0 for dur
// seconds, its key lit as long: a note of a song or of an agent's. It
// answers the voice, or nil when the Keys cannot sound the note.
func (k *keyboard) playNote(midi, vel int, t0, dur float64) *keyVoice {
	ctx := k.ensureGraph()
	if !ctx.Truthy() || midi < keysynth.RangeLow || midi > keysynth.RangeHigh {
		return nil
	}
	v := k.startVoice(ctx, midi, t0)
	v.g.Get("gain").Call("setValueAtTime", keysynth.VelocityGain(vel), t0)
	v.release(t0+dur, false)
	k.timedAdd(midi, t0, dur)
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
	return v
}

// linkValue is the file for a link, when it is small enough to carry.
func (p *midiPlayer) linkValue() string {
	if len(p.data) == 0 || len(p.data) > playerLinkMax {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(p.data)
}

// loadLinked loads the file a link carries, stopped at its start.
func (p *midiPlayer) loadLinked(v string) {
	b, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil {
		return
	}
	if _, err := p.load("link.mid", b); err != nil {
		aud.showAudioStatus("MIDI: " + err.Error())
	}
}

// isMIDIFile reports whether name is a MIDI file's.
func isMIDIFile(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".mid") || strings.HasSuffix(n, ".midi") || strings.HasSuffix(n, ".smf")
}

// loadFile reads a File the hand gave (a drop, the picker) and plays it.
func (p *midiPlayer) loadFile(f js.Value) {
	name := f.Get("name").String()
	p.clock() // inside the gesture: the audio may start
	go func() {
		ab, err := scene.Await(f.Call("arrayBuffer"))
		if err != nil {
			aud.showAudioStatus("MIDI: " + err.Error())
			return
		}
		if _, err := p.play(name, arrayBytes(ab)); err != nil {
			aud.showAudioStatus("MIDI: " + err.Error())
		}
	}()
}

// buildModule puts the Player module in parent before before: PLAY and
// LOOP, the tempo scale, where
// the song is, STOP and LOAD.
func (p *midiPlayer) buildModule(parent, before js.Value) {
	mod, row := newCellModule("mp-module", "Player", doc("player"))
	parent.Call("insertBefore", mod, before) // in the page first: the cells are found by id

	sw := dom.Doc.Call("createElement", "span")
	sw.Set("className", "pcell axcol vmcell gen-cell")
	for _, s := range [][3]string{{"mp-play", "Play", doc("mp-play")}, {"mp-loop", "Loop", doc("mp-loop")}} {
		l := dom.Doc.Call("createElement", "label")
		l.Set("className", "grp")
		l.Get("style").Set("cursor", "pointer")
		l.Set("title", s[2])
		in := dom.Doc.Call("createElement", "input")
		in.Set("type", "checkbox")
		in.Set("className", "sw")
		in.Set("id", s[0])
		l.Call("appendChild", in)
		l.Call("appendChild", dom.Doc.Call("createTextNode", " "+s[1]))
		sw.Call("appendChild", l)
	}
	row.Call("appendChild", sw)

	drumKnobCellApply(row, synthKnob{id: "mp-rate", label: "rate", min: 25, max: 400, step: 1, def: 100, key: "pr", help: doc("mp-rate")},
		func(v float64) {
			if p.song != nil && sharedAudioCtx.Truthy() {
				p.song.ScaleSet(v/100, sharedAudioCtx.Get("currentTime").Float())
			} else if p.song != nil {
				p.song.ScaleSet(v/100, 0)
			}
		})

	cell := dom.Doc.Call("createElement", "span")
	cell.Set("className", "pcell axcol vmcell gen-cell")
	bay := dom.Doc.Call("createElement", "span")
	bay.Set("className", "grp vmbay")
	lbl := dom.Doc.Call("createElement", "span")
	lbl.Set("className", "ledlbl")
	lbl.Set("textContent", "pos")
	bay.Call("appendChild", lbl)
	p.pos = dom.Doc.Call("createElement", "span")
	p.pos.Set("className", "led")
	p.pos.Set("id", "mp-pos-led")
	p.pos.Call("setAttribute", "data-meter", "")
	p.pos.Set("title", doc("mp-pos-led"))
	p.pos.Set("textContent", notesched.Clock(0))
	bay.Call("appendChild", p.pos)
	cell.Call("appendChild", bay)
	picker := dom.Doc.Call("createElement", "input")
	picker.Set("type", "file")
	picker.Set("accept", ".mid,.midi,.smf,audio/midi")
	picker.Get("style").Set("display", "none")
	picker.Set("id", "mp-file")
	cell.Call("appendChild", picker)
	for _, b := range [][3]string{{"mp-stop", "Stop", doc("mp-stop")}, {"mp-load", "Load", doc("mp-load")}} {
		g := dom.Doc.Call("createElement", "span")
		g.Set("className", "grp btn-row demo-btn")
		btn := dom.Doc.Call("createElement", "button")
		btn.Set("className", "pushbtn")
		btn.Set("id", b[0])
		btn.Set("title", b[2])
		btn.Call("setAttribute", "data-press", "")
		g.Call("appendChild", btn)
		bl := dom.Doc.Call("createElement", "span")
		bl.Set("className", "btn-lbl")
		bl.Set("textContent", b[1])
		g.Call("appendChild", bl)
		cell.Call("appendChild", g)
	}
	row.Call("appendChild", cell)

	dom.On(picker, "change", func(js.Value, []js.Value) any {
		if fs := picker.Get("files"); fs.Truthy() && fs.Get("length").Int() > 0 {
			p.loadFile(fs.Index(0))
		}
		picker.Set("value", "")
		return nil
	})
	p.picker = picker
	p.boot()
}

// wire wires the Player's switches and buttons, once its module is in the
// page.
func (p *midiPlayer) wire() {
	wireSwitch("mp-play", func(on bool) {
		if on {
			p.start()
			return
		}
		if p.song != nil && sharedAudioCtx.Truthy() {
			p.song.Pause(sharedAudioCtx.Get("currentTime").Float())
		}
	})
	wireSwitch("mp-loop", func(on bool) {
		if p.song != nil {
			p.song.LoopSet(on)
		}
	})
	dom.On(dom.Doc.Call("getElementById", "mp-stop"), "click", func(js.Value, []js.Value) any {
		p.halt()
		return nil
	})
	dom.On(dom.Doc.Call("getElementById", "mp-load"), "click", func(js.Value, []js.Value) any {
		p.picker.Call("click")
		return nil
	})
}

// boot takes MIDI files dropped on the page, and gives window.rackmidi:
// rackmidi(base64) plays a file, rackmidi("") stops, and either answers
// what is loaded and where it is.
func (p *midiPlayer) boot() {
	dom.Doc.Call("addEventListener", "drop", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		dt := a[0].Get("dataTransfer")
		if !dt.Truthy() || dt.Get("files").Get("length").Int() == 0 {
			return nil
		}
		f := dt.Get("files").Index(0)
		if !isMIDIFile(f.Get("name").String()) {
			return nil
		}
		a[0].Call("preventDefault")
		p.loadFile(f)
		return nil
	}))
	js.Global().Set("rackmidi", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) > 0 && a[0].Type() == js.TypeString {
			if v := a[0].String(); v == "" {
				p.halt()
			} else if b, err := base64.StdEncoding.DecodeString(v); err != nil {
				return "error: " + err.Error()
			} else if _, err := p.play("agent.mid", b); err != nil {
				return "error: " + err.Error()
			}
		}
		return p.state()
	}))
}

// state is what is loaded and where, as rackmidi answers it.
func (p *midiPlayer) state() string {
	if p.song == nil {
		return ""
	}
	now := 0.0
	if sharedAudioCtx.Truthy() {
		now = sharedAudioCtx.Get("currentTime").Float()
	}
	st := "stopped"
	if p.song.Playing() {
		st = "playing"
	}
	return p.name + " " + st + " " + notesched.Clock(p.song.Position(now)) + "/" + notesched.Clock(p.song.Length())
}
