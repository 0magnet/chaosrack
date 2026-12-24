//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/base64"
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The Looper on the page: pkg/looper keeps what is played on the Keys and the
// Drums in layers and says what is due, and each layer plays it on voices and
// a Mixer column of its own, as the native rack's (rackhost/looper.go).

const (
	loopTick      = 25   // between looks at what is due, in milliseconds
	loopLookahead = 0.15 // how far ahead a note is started, in seconds
	// loopHiddenAhead is that with the page hidden, whose timers then run
	// about once a second.
	loopHiddenAhead = 1.5
	// loopPanelAhead is that as the panel is brought out, which has kept the
	// page busy for two seconds.
	loopPanelAhead = 3
	// loopSourcesMost is the oscillators of all the layers together.
	loopSourcesMost = 240
)

// loopVoices is what plays one layer.
type loopVoices struct {
	pool   voicePool
	room   synthRoom
	sway   synthSway
	stereo keysStereo
	tone   keysTone
	sound  keysynth.Params // what the pool, the room, the LFO and the stereo are set to
	voice  string          // what sound was read from
	hits   []drumSounding
	kit    js.Value // where its drums go
	out    js.Value // its level, into the Mixer
	ear    js.Value // what its figure hears: out, and the Keys while they play into it
	level  float64
	mute   bool
	cells  []js.Value
	drawn  string
}

// loopRack is the Looper module.
type loopRack struct {
	loop   looper.Loop
	layers [looper.LayersMost]loopVoices
	ctx    js.Value
	due    []looper.Due
	tickFn js.Func
	timer  js.Value

	screen, press js.Value // the status, and the big button
	presses       js.Value // where the buttons' switches are, out of sight
	said          string
	head          int // the picture's column lit, -1 for none
	cellBuf       []looper.Cell
	drawnEdits    int
	hand          int    // the layer whose ear has the Keys, -1 for none
	link          string // the loop as a link has it, at linkEdits
	linkEdits     int
}

var loops = func() *loopRack {
	l := &loopRack{head: -1, hand: -1, drawnEdits: -1, linkEdits: -1, cellBuf: make([]looper.Cell, looper.PictureColumns)}
	for i := range l.layers {
		l.layers[i].level = looper.LevelDefault / 100
	}
	return l
}()

// now is the audio clock, or 0 before there is one.
func (l *loopRack) now() float64 {
	if !l.ctx.Truthy() {
		return 0
	}
	return l.ctx.Get("currentTime").Float()
}

// ensureGraph makes the layers' way to the Mixer.
func (l *loopRack) ensureGraph() bool {
	ctx := acquireAudioCtx("looper")
	if !ctx.Truthy() {
		return false
	}
	l.ctx = ctx
	drums.ensureGraph() // the hits are rendered by the Drums bay
	mixEnsure(ctx)
	for i := range l.layers {
		v := &l.layers[i]
		if v.out.Truthy() {
			continue
		}
		v.out = ctx.Call("createGain")
		v.out.Get("gain").Set("value", v.gain())
		v.out.Call("connect", mixIn(looper.ColumnKey(i)))
		v.ear = ctx.Call("createGain")
		v.out.Call("connect", v.ear)
		v.sound = keysynth.ParamsOfState("")
		v.pool.sound, v.room.sound, v.sway.sound, v.stereo.sound = &v.sound, &v.sound, &v.sound, &v.sound
		v.pool.sway = &v.sway
		v.pool.master = ctx.Call("createGain")
		in := v.stereo.connect(ctx, v.out)
		v.tone.sound = &v.sound
		v.tone.join(ctx, v.pool.master, in, &v.room, 0)
		v.kit = ctx.Call("createGain")
		v.kit.Call("connect", v.out)
	}
	return true
}

// handFollow has the figure of the layer being played hear the Keys.
func (l *loopRack) handFollow() {
	to := -1
	if l.ctx.Truthy() && keys.stereo.direct.Truthy() {
		to = l.loop.Taking(l.now())
	}
	if to == l.hand {
		return
	}
	for _, out := range []js.Value{keys.stereo.direct, keys.stereo.through} {
		if l.hand >= 0 {
			out.Call("disconnect", l.layers[l.hand].ear)
		}
		if to >= 0 {
			out.Call("connect", l.layers[to].ear)
		}
	}
	l.hand = to
}

// gain is the layer's level, or 0 while it is muted.
func (v *loopVoices) gain() float64 {
	if v.mute {
		return 0
	}
	return v.level
}

// gainSet has the layer heard at its level.
func (v *loopVoices) gainSet() {
	if v.out.Truthy() {
		gainSet(v.out, v.gain())
	}

}

// voiceSet gives the layer's notes from now on the sound voice.
func (v *loopVoices) voiceSet(voice string) {
	v.voice = voice
	p, level := keysynth.ParamsOfVoice(voice)
	v.sound = p
	gainSet(v.pool.master, level*keysHeadroom)
	v.tone.level = level * keysHeadroom
	v.tone.update()
	v.pool.retune()
	v.room.update()
	v.sway.update()
	v.stereo.update()
}

// strike sounds a note of the layer's at audio time t for dur seconds.
func (v *loopVoices) strike(ctx js.Value, key, vel int, t, dur float64) {
	low := key
	if m, ok := v.pool.tuningLowest(t); ok {
		low = min(low, m)
	}
	v.pool.strike(ctx, key, t, keysynth.VelocityGain(vel), low).release(t+dur, false)
	v.stereo.fanDeal(ctx, &v.pool, t, nil)
}

// quiet lets go of everything the layer sounds and is about to.
func (v *loopVoices) quiet(now float64) {
	for _, n := range v.pool.notes {
		switch {
		case n.start > now:
			n.steal(now)
		case n.relAt > now:
			n.release(now, true)
		}
	}
	for _, h := range v.hits {
		if h.to <= now {
			continue
		}
		g := h.g.Get("gain")
		g.Call("cancelScheduledValues", now)
		g.Call("setValueAtTime", g.Get("value"), now)
		g.Call("linearRampToValueAtTime", 0, now+drumFade)
		h.src.Call("stop", now+drumFade+0.001)
	}
	v.hits = v.hits[:0]
}

// loopVoice is the Keys' sound as it is set.
func loopVoice() string {
	return keysynth.Voice(synth, fgFloat(dom.Doc.Call("getElementById", "keys-lvl"))/100)
}

// clock tells the loop where the Matrix is and how late the speakers are.
func (l *loopRack) clock(now float64) {
	if tm.restarted {
		tm.restarted = false
		l.loop.DrumsStopped()
	}
	if b, on := tm.beatNow(now); on {
		l.loop.Drums(b)
	} else {
		l.loop.DrumsStopped()
	}
	lag := 0.0
	for _, k := range []string{"baseLatency", "outputLatency"} {
		if v := l.ctx.Get(k); v.Type() == js.TypeNumber && v.Float() > 0 {
			lag += v.Float()
		}
	}
	l.loop.Lag = min(lag, looper.LagMost)
}

// tick starts what is due soon, and stops the timer once nothing plays.
func (l *loopRack) tick() {
	if dom.Doc.Get("hidden").Bool() {
		l.tickAhead(loopHiddenAhead)
		return
	}
	l.tickAhead(loopLookahead)
}

// tickAhead is tick for ahead seconds from now: longer before what will keep
// the page busy, or the music would stop for it.
func (l *loopRack) tickAhead(ahead float64) {
	if !l.ctx.Truthy() {
		return
	}
	now := l.now()
	l.clock(now)
	n := max(l.loop.Layers(), 1)
	l.due = l.loop.Due(now, now+ahead, l.due[:0])
	for _, d := range l.due {
		v, t := &l.layers[d.Layer], max(d.At, now)
		if d.Note.Drum {
			v.kit.Get("gain").Set("value", drums.p.Level*drumkit.Headroom)
			drums.strikeInto(v.kit, &v.hits, int(d.Note.Key), int(d.Note.Velocity), t, true)
			continue
		}
		if voice := l.loop.Layer(d.Layer).Voice; voice != v.voice {
			v.voiceSet(voice)
		}
		v.pool.sourcesMost = loopSourcesMost / n
		v.strike(l.ctx, int(d.Note.Key), int(d.Note.Velocity), t, d.Dur)
	}
	if s := l.loop.State(); (s == looper.Empty || s == looper.Stopped) && l.timer.Truthy() {
		js.Global().Call("clearInterval", l.timer)
		l.timer = js.Undefined()
	}
}

// run starts the timer, if it is not running.
func (l *loopRack) run() {
	if l.timer.Truthy() {
		return
	}
	if l.tickFn.IsUndefined() {
		l.tickFn = dom.FuncOf(func(js.Value, []js.Value) any {
			l.tick()
			return nil
		})
	}
	l.timer = js.Global().Call("setInterval", l.tickFn, loopTick)
}

// push presses the button id: a hand, a key, a pedal or an agent.
func (l *loopRack) push(id string) {
	if id == looper.ControlPress && !l.ensureGraph() {
		return
	}
	now := l.now()
	if l.ctx.Truthy() {
		l.clock(now)
	}
	switch id {
	case looper.ControlPress:
		l.loop.Press(now)
	case looper.ControlUndo:
		l.loop.Undo()
	case looper.ControlStop:
		l.loop.Stop(now)
	case looper.ControlClear:
		l.loop.Clear()
	default:
		if i, ok := looper.LayerOf(id, looper.ControlVoice); ok {
			l.loop.VoiceSet(i, loopVoice())
		}
	}
	for i := range l.layers {
		if i >= l.loop.Layers() || !l.loop.Sounding() {
			l.layers[i].quiet(now)
		}
	}
	if s := l.loop.State(); s != looper.Empty && s != looper.Stopped {
		l.run()
		l.tick()
	}
	l.show()
}

// The Keys and the Drums, as the loop hears them.

func (l *loopRack) heard(key int, at, level float64) {
	l.loop.Strike(key, keysynth.VelocityOf(level), at)
}
func (l *loopRack) letGo(key int, at float64) { l.loop.Release(key, at) }
func (l *loopRack) passed(key int, at, dur, level float64) {
	l.loop.Pass(key, keysynth.VelocityOf(level), at, dur)
}

// show draws the module as the loop is. Every frame calls it, and it touches
// the page only for what has changed.
func (l *loopRack) show() {
	l.handFollow()
	if !l.screen.Truthy() {
		return
	}
	if s := l.loop.Status(); s != l.said {
		l.said = s
		setDotText(l.screen, s)
		l.press.Set("className", loopPressLook(l.loop.State()))
	}
	taking := l.loop.State() == looper.Recording || l.loop.State() == looper.Layering
	if e := l.loop.Edits(); e != l.drawnEdits || taking {
		l.drawnEdits = e
		l.cellsShow()
	}
	head := -1
	if l.loop.Sounding() {
		head = min(int(l.loop.Position(l.now())*looper.PictureColumns), looper.PictureColumns-1)
	}
	if head == l.head {
		return
	}
	for i := range l.layers {
		movePH(l.layers[i].cells, l.head, head)
	}
	l.head = head
}

// loopLayerClass is each layer's class, which has its color.
var loopLayerClass = [looper.LayersMost]string{"loop-layer-1", "loop-layer-2", "loop-layer-3", "loop-layer-4"}

// loopPressLook is the big button's classes in a state.
func loopPressLook(s looper.State) string {
	switch s {
	case looper.Recording, looper.Layering:
		return "loop-press loop-taking"
	case looper.Playing:
		return "loop-press loop-playing"
	}
	return "loop-press"
}

// cellsShow lights each layer's row of the picture where it holds a note.
func (l *loopRack) cellsShow() {
	for i := range l.layers {
		v := &l.layers[i]
		l.loop.Cells(i, l.cellBuf)
		var b strings.Builder
		for _, c := range l.cellBuf {
			b.WriteByte("0123"[c])
		}
		s := b.String()
		if s == v.drawn || len(v.cells) == 0 {
			continue
		}
		for c := range s {
			if v.drawn != "" && v.drawn[c] == s[c] {
				continue
			}
			cl := v.cells[c].Get("classList")
			cl.Call("toggle", "on", s[c] != '0')
			cl.Call("toggle", "loop-struck", l.cellBuf[c] == looper.CellStruck)
		}
		v.drawn = s
	}
}

// linkValue is the loop as a link carries it, or nothing for an empty one or
// one too long for a link.
func (l *loopRack) linkValue() string {
	if e := l.loop.Edits(); e != l.linkEdits {
		l.linkEdits, l.link = e, ""
		if b := l.loop.Encode(); len(b) > 0 && len(b) <= looper.LinkMost {
			l.link = base64.RawURLEncoding.EncodeToString(b)
		}
	}
	return l.link
}

// linkSet loads the loop a link carries, stopped. The loop already here plays
// on, so a preset saved with it can be recalled over it.
func (l *loopRack) linkSet(v string) {
	if v == l.linkValue() {
		return
	}
	b, err := base64.RawURLEncoding.DecodeString(v)
	if err == nil {
		if l.loop.State() != looper.Empty {
			l.push(looper.ControlClear)
		}
		err = l.loop.Decode(b)
	}
	if err != nil {
		aud.showAudioStatus("loop: " + err.Error())
	}
	l.show()
}

// buildModule puts the Looper module in parent before before.
func (l *loopRack) buildModule(parent, before js.Value) {
	l.loop.Voice = loopVoice
	mod := loopEl("div", "sect gen-osc keys-sect", "")
	mod.Set("id", "looper-module")
	hdr := loopEl("div", "sect-hdr", doc("looper"))
	hdr.Set("textContent", "Looper")
	mod.Call("appendChild", hdr)
	l.presses = loopEl("span", "", "")
	l.presses.Set("hidden", true)
	mod.Call("appendChild", l.presses)
	parent.Call("insertBefore", mod, before) // in the page first: the cells are found by id
	flex := loopEl("div", "row keysflex", "")
	mod.Call("appendChild", flex)

	row := loopEl("div", "vmrow", "")
	flex.Call("appendChild", row)
	big := l.pushCell(row, looper.ControlPress, "loop")
	big.Get("classList").Call("add", "loop-big")
	l.press = big.Call("querySelector", "button")
	l.press.Set("className", "loop-press")
	snap := synthSelect{id: looper.ControlSnap, label: "snap", help: doc(looper.ControlSnap), def: looper.SnapOptions[0], key: "lsn",
		apply: func(v string) { l.loop.Snap = int(parseOr0(v)) }}
	for _, o := range looper.SnapOptions {
		snap.opts = append(snap.opts, synthOpt{value: o, text: map[string]string{"0": "off", "1": "1/4", "2": "1/8", "4": "1/16"}[o], help: doc(looper.ControlSnap + "=" + o)})
	}
	synthSelectCell(row, snap)
	for _, b := range [][2]string{{looper.ControlUndo, "undo"}, {looper.ControlStop, "stop"}, {looper.ControlClear, "clear"}} {
		l.pushCell(row, b[0], b[1])
	}

	body := loopEl("div", "loop-body", "")
	body.Get("style").Set("width", rowRestWidth(2))
	flex.Call("appendChild", body)
	l.screen = dotDisplayN(l.loop.Status(), false, dispFullChars)
	l.screen.Set("id", looper.ControlStatus)
	l.screen.Call("setAttribute", "data-meter", "")

	l.screen.Set("title", doc(looper.ControlStatus))
	body.Call("appendChild", l.screen)
	l.buildPicture(body)

	own := loopEl("div", "vmrow loop-layers", "")
	body.Call("appendChild", own)
	for i := range l.layers {
		l.buildLayerCell(own, i)
	}
	synthCellsBuild(own, clockCells())
	l.show()

	keyCapture(func(e js.Value) {
		if id, ok := loopKey(e); ok {
			e.Call("preventDefault")
			e.Call("stopPropagation")
			l.push(id)
		}
	}, func(js.Value) {})
}

// loopEl is a new element of class cls with the tooltip help.
func loopEl(tag, cls, help string) js.Value {
	e := dom.Doc.Call("createElement", tag)
	e.Set("className", cls)
	if help != "" {
		e.Set("title", help)
	}
	return e
}

// pushCell is a cell with one button, id.
func (l *loopRack) pushCell(row js.Value, id, label string) js.Value {
	cell := loopEl("span", "pcell axcol vmcell gen-cell", doc(id))
	top := loopEl("span", "punit-top", "")
	name := loopEl("span", "plabel", "")
	name.Set("textContent", label)
	top.Call("appendChild", name)
	cell.Call("appendChild", top)
	b := l.pushButton(id, "pushbtn loop-push")
	cell.Call("appendChild", b)
	row.Call("appendChild", cell)
	return cell
}

// pushButton is the face of the press id: a switch out of sight, as the
// grid's back is, which an agent finds among the controls, and which springs
// back. The button works as it goes down, since a loop is timed by it.
func (l *loopRack) pushButton(id, cls string) js.Value {
	return pressButton(l.presses, id, cls, doc(strings.TrimRight(id, "1234")), func() { l.push(id) })
}

// pressButton is the face of the press id, whose switch goes in holder out of
// sight, and press what it does.
func pressButton(holder js.Value, id, cls, help string, press func()) js.Value {
	b := loopEl("button", cls, help)
	b.Call("setAttribute", "data-sets", id+"=1")
	sw := loopEl("input", "sw", help)
	sw.Set("type", "checkbox")
	sw.Set("id", id)
	holder.Call("appendChild", sw)
	wireSwitch(id, func(on bool) {
		if on {
			press()
			setSwitch(id, false)
		}
	})
	down := false
	dom.On(b, "pointerdown", func(js.Value, []js.Value) any {
		down = true
		setSwitch(id, true)
		return nil
	})
	// A click with no pointer before it is the keyboard's.
	dom.On(b, "click", func(js.Value, []js.Value) any {
		if !down {
			setSwitch(id, true)
		}
		down = false
		return nil
	})
	return b
}

// buildPicture puts the loop's picture in body, a row for each layer.
func (l *loopRack) buildPicture(body js.Value) {
	pic := loopEl("div", "loop-picture", doc("loop-picture"))
	for i := range l.layers {
		row := loopEl("div", "loop-row "+loopLayerClass[i], "")
		mark := loopEl("span", "loop-name", "")
		mark.Set("textContent", strconv.Itoa(i+1))
		row.Call("appendChild", mark)
		cells := loopEl("div", "loop-cells", "")
		var b strings.Builder
		for c := range looper.PictureColumns {
			if c > 0 && c%(looper.PictureColumns/4) == 0 {
				b.WriteString(`<span class="loop-cell loop-quarter"`)
			} else {
				b.WriteString(`<span class="loop-cell"`)
			}
			b.WriteString(` data-loop="` + strconv.Itoa(i) + ` ` + strconv.Itoa(c) + `"></span>`)
		}
		cells.Set("innerHTML", b.String())
		row.Call("appendChild", cells)
		pic.Call("appendChild", row)
		l.layers[i].cells = tmChildren(cells)
	}
	body.Call("appendChild", pic)
}

// buildLayerCell is layer i's level, its mute and SND.
func (l *loopRack) buildLayerCell(row js.Value, i int) {
	n := strconv.Itoa(i + 1)
	v := &l.layers[i]
	id := looper.ControlLevel + n
	drumKnobCellApply(row, synthKnob{id: id, label: "lvl " + n, max: 100, step: 1, def: looper.LevelDefault, key: "ll" + n, help: doc(looper.ControlLevel)},
		func(to float64) {
			v.level = to / 100
			v.gainSet()
		})
	cell := row.Get("lastElementChild")
	cell.Get("classList").Call("add", loopLayerClass[i])
	own := loopEl("span", "loop-own", "")
	mute := loopEl("label", "grp", doc(looper.ControlMute))
	in := loopEl("input", "sw", "")
	in.Set("type", "checkbox")
	in.Set("id", looper.ControlMute+n)
	mute.Call("appendChild", in)
	mute.Call("appendChild", dom.Doc.Call("createTextNode", " mute"))
	own.Call("appendChild", mute)
	snd := loopEl("span", "grp btn-row", "")
	snd.Call("appendChild", l.pushButton(looper.ControlVoice+n, "pushbtn"))
	name := loopEl("span", "btn-lbl", "")
	name.Set("textContent", "snd")
	snd.Call("appendChild", name)
	own.Call("appendChild", snd)
	cell.Call("appendChild", own)
	wireSwitch(looper.ControlMute+n, func(on bool) {
		v.mute = on
		v.gainSet()
	})
}

// loopKey is the button a keydown presses, and whether it presses one
// (looper.KeyPress).
func loopKey(e js.Value) (string, bool) {
	if e.Get("repeat").Bool() || e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool() || e.Get("altKey").Bool() ||
		keyTargetTakesText(e.Get("target")) {
		return "", false
	}
	return looper.KeyPress(e.Get("key").String())
}

// beatNow is where the Matrix's clock is, and whether anything is lit for it
// to play.
func (to *tonematrix) beatNow(now float64) (looper.Beat, bool) {
	if _, running := to.beat(now); !running || !to.clock && !to.lit() {
		return looper.Beat{}, false
	}
	step := to.stepDur()
	return looper.Beat{
		At:    to.next - float64(to.columns%tmPerBeat)*step,
		Count: to.columns / tmPerBeat, Seconds: step * tmPerBeat,
		PerBar: looper.PerBar(tmStepCount(), to.beatsPerBar()),
	}, true
}

// lit reports whether a pad or a drum lane is on inside the loop.
func (to *tonematrix) lit() bool {
	steps := tmStepCount()
	for c := range steps {
		for _, on := range to.pat[c] {
			if on {
				return true
			}
		}
	}
	for d := range loopBeats() * to.perBeat {
		for _, on := range to.drum[d] {
			if on {
				return true
			}
		}
	}
	return false
}

// skip moves the clock on past now in whole steps, so what keeps time with it
// stays in step over a gap: a hidden page, or a machine asleep.
func (to *tonematrix) skip(now float64) {
	n := math.Ceil((now + 0.05 - to.next) / to.stepDur())
	to.next += n * to.stepDur()
	to.step = (to.step + int(n)) % tmStepCount()
	to.columns += int64(n)
	to.due, to.ddue = to.due[:0], to.ddue[:0]
}
