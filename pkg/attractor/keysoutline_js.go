//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// The Synth bay's outline wave on the page (pkg/outline), as the native
// rack's (rackhost/keyoutline.go). A note has an oscillator for each of the
// curve's three axes, each the axis's own series, which the browser cuts to
// what the note has room for. Six gains mix them to the left and the right,
// and all the notes' gains follow the same six numbers, so a turn is those
// numbers moving. Another outline comes with oscillators and gains of its own,
// the two change over, and the ones before go: a second set kept silent on
// every note cost the audio thread as much as the one heard.

// keysOutline is which outline the notes play.
type keysOutline struct {
	source OutlineSource
	scene  OutlineScene
	ctx    js.Value
	sets   [2]keysOutlineSet
	live   int     // the set that is heard
	from   float64 // the audio time it is heard from
	quiet  float64 // the audio time the other is silent from
	// next is what waits for that.
	next    *outline.Cycle
	waiting bool
	turn    [3][3]float64
	notes   []*keyOutline
	press   error // why the last press of FREEZE took nothing
	shown   string
	last    float64 // when it was last looked at, in milliseconds
}

// keysOutlineSet is one outline as the notes play it.
type keysOutlineSet struct {
	loud  outline.Loudness
	note  float64
	waves [3]js.Value    // its axes, as periodic waves
	mix   [2][3]js.Value // the six numbers, constant sources
}

// keyOutline is one wave of one note.
type keyOutline struct {
	voice *keyVoice
	hz    float64
	out   js.Value // where its left and right meet
	// now is what plays it, and was what did until the last change over.
	now, was keyOutlineOscs
}

// keyOutlineOscs is one outline on one note's wave.
type keyOutlineOscs struct {
	oscs   []js.Value
	gains  []js.Value
	routes []swayWire
}

var keysLines keysOutline

// keysOutlineFade is the time constant one outline takes over from another
// with, and keysOutlineQuiet when the one before is silent.
const (
	keysOutlineFade  = outline.SoundFadeSeconds / 2.5
	keysOutlineQuiet = 9 * keysOutlineFade
	// keysOutlineTurn is a turn's: two steps of the native rack's in one.
	keysOutlineTurn = 1.6 * outline.SoundTurnSeconds
)

// keysOutlineCost is how many more sources than a plain wave one note's wave
// is.
const keysOutlineCost = 2

func (o *keysOutline) ensure(ctx js.Value) {
	if o.ctx.Truthy() {
		return
	}
	o.ctx = ctx
	for i := range o.sets {
		s := &o.sets[i]
		for side := range s.mix {
			for axis := range s.mix[side] {
				c := ctx.Call("createConstantSource")
				c.Get("offset").Set("value", 0)
				c.Call("start")
				s.mix[side][axis] = c
			}
		}
		s.take(ctx, nil)
	}
	o.next, o.waiting = o.source.Cycle, true
	o.move(ctx.Get("currentTime").Float())
}

// take has the set play c, or nothing for nil.
func (s *keysOutlineSet) take(ctx js.Value, c *outline.Cycle) {
	s.loud, s.note = outline.Loudness{}, 1
	if c == nil {
		c = &outline.Cycle{Note: 1, Harmonics: make([][3]complex128, 1)}
	} else {
		s.loud, s.note = c.Loudness(), float64(max(c.Note, 1))
	}
	for axis := range s.waves {
		re, im := make([]float32, len(c.Harmonics)+1), make([]float32, len(c.Harmonics)+1)
		for k, h := range c.Harmonics {
			re[k+1], im[k+1] = float32(real(h[axis])), float32(-imag(h[axis]))
		}
		s.waves[axis] = ctx.Call("createPeriodicWave", float32ArrayOf(re), float32ArrayOf(im), map[string]any{"disableNormalization": true})
	}
}

// mixTo moves the set's six numbers to m from audio time t.
func (s *keysOutlineSet) mixTo(m outline.Mix, t, glide float64) {
	for side := range s.mix {
		for axis, c := range s.mix[side] {
			c.Get("offset").Call("setTargetAtTime", m[side][axis], t, glide)
		}
	}
}

// move has the notes go over to the outline that waits, once there is a set
// to put it in.
func (o *keysOutline) move(now float64) {
	if !o.waiting || now < o.quiet {
		return
	}
	o.waiting = false
	was := &o.sets[o.live]
	o.live = 1 - o.live
	s := &o.sets[o.live]
	s.take(o.ctx, o.next)
	live := o.notes[:0]
	for _, n := range o.notes {
		if n.voice.end <= now {
			continue
		}
		live = append(live, n)
		n.leave()
		n.was = n.now
		n.play(o.ctx, s, now+keysOutlineLead)
		if slices.ContainsFunc(n.was.oscs, n.voice.watched.Equal) {
			n.voice.endWatch(n.now.oscs[0]) // the note goes on past the ones that stop
		}
		n.follow(o.ctx)
		for _, osc := range n.was.oscs {
			osc.Call("stop", min(now+keysOutlineQuiet, n.voice.end))
		}
	}
	clear(o.notes[len(live):])
	o.notes = live
	was.mixTo(outline.Mix{}, now+keysOutlineLead, keysOutlineFade)
	s.mixTo(s.loud.Mix(o.turn), now+keysOutlineLead, keysOutlineFade)
	o.from, o.quiet = now+keysOutlineLead, now+keysOutlineLead+keysOutlineQuiet
}

// keysOutlineLead is how far ahead new oscillators are set to start, so that a
// note's three all do on the same sample.
const keysOutlineLead = 0.01

// play has the wave play set s from audio time t0 on.
func (n *keyOutline) play(ctx js.Value, s *keysOutlineSet, t0 float64) {
	v := n.voice
	t0 = max(t0, v.start)
	p := &n.now
	*p = keyOutlineOscs{}
	for axis := range s.waves {
		osc := ctx.Call("createOscillator")
		osc.Call("setPeriodicWave", s.waves[axis])
		osc.Get("frequency").Set("value", n.hz/s.note)
		for side := range s.mix {
			g := ctx.Call("createGain")
			g.Get("gain").Set("value", 0)
			s.mix[side][axis].Call("connect", g.Get("gain"))
			p.routes = append(p.routes, swayWire{s.mix[side][axis], g.Get("gain")})
			osc.Call("connect", g)
			g.Call("connect", n.out, 0, side)
			p.gains = append(p.gains, g)
		}
		osc.Call("start", t0)
		p.oscs = append(p.oscs, osc)
	}
	v.srcs = append(v.srcs, p.oscs...)
	v.mods = append(v.mods, p.routes...) // swayLeave lets go of them
}

// follow has the oscillators just made bend and shake as the note's others do,
// and stop with them.
func (n *keyOutline) follow(ctx js.Value) {
	v := n.voice
	for _, osc := range n.now.oscs {
		tuneSource(osc, v.tuning.Glides())
		v.follows(v.slide, []js.Value{osc})
		v.follows(v.bend, []js.Value{osc})
		if v.sway.moves(keysynth.LFODestPitch) {
			v.mods = append(v.mods, v.sway.cents(ctx, keysynth.LFODestPitch, osc.Get("detune"))...)
		}
		if v.released {
			osc.Call("stop", v.end)
		}
	}
}

// leave lets go of what the change over before the last left silent.
func (n *keyOutline) leave() {
	if n.was.oscs == nil {
		return
	}
	v := n.voice
	gone := func(p js.Value) bool {
		return slices.ContainsFunc(n.was.routes, func(r swayWire) bool { return r.param.Equal(p) }) ||
			slices.ContainsFunc(n.was.oscs, func(o js.Value) bool { return o.Get("detune").Equal(p) })
	}
	v.mods = slices.DeleteFunc(v.mods, func(r swayWire) bool {
		if !gone(r.param) {
			return false
		}
		r.from.Call("disconnect", r.param)
		return true
	})
	v.srcs = slices.DeleteFunc(v.srcs, func(s js.Value) bool {
		return slices.ContainsFunc(n.was.oscs, s.Equal)
	})
	for _, g := range n.was.gains {
		g.Call("disconnect")
	}
	n.was = keyOutlineOscs{}
}

// start is a wave of the note v at hz from audio time t0, its left and right
// on one node.
func (o *keysOutline) start(ctx js.Value, v *keyVoice, hz, t0 float64) js.Value {
	o.ensure(ctx)
	n := &keyOutline{voice: v, hz: hz, out: ctx.Call("createChannelMerger", 2)}
	n.play(ctx, &o.sets[o.live], t0)
	o.notes = append(o.notes, n)
	v.sided = true
	return n.out
}

// turnTo has the outline heard turned by turn from audio time now on, but not
// before a change over, which would undo it: a model that stands still never
// says again how it is turned.
func (o *keysOutline) turnTo(turn [3][3]float64, now float64) {
	if turn == o.turn {
		return
	}
	o.turn = turn
	s := &o.sets[o.live]
	s.mixTo(s.loud.Mix(turn), max(now, o.from), keysOutlineTurn)
}

// tick follows the model: its curve, and how it is turned.
func (o *keysOutline) tick() {
	field := dom.Doc.Call("getElementById", OutlineFrozenID)
	if !field.Truthy() {
		return
	}
	playing := synth.Shape == keysynth.ShapeOutline
	if !playing && frameNowMs-o.last < outlineRestMs && frameNowMs >= o.last {
		return // nobody hears it: only what FREEZE says is to follow
	}
	o.last = frameNowMs
	o.scene = outlineSceneNow(field.Get("value").String(), playing)
	changed, hold := o.source.Look(o.scene, frameNowMs)
	if hold != "" {
		outlineFrozenSet(hold)
		return
	}
	if changed {
		o.press = nil
		o.next, o.waiting = o.source.Cycle, true
	}
	o.show(field)
	if !o.ctx.Truthy() {
		return
	}
	var turn [3][3]float64
	for row := range turn {
		for col := range turn[row] {
			turn[row][col] = float64(view.modelMat.At(row, col))
		}
	}
	now := o.ctx.Get("currentTime").Float()
	o.turnTo(turn, now)
	o.move(now)
	if now >= o.quiet {
		for _, n := range o.notes {
			n.leave()
		}
	}
}

// outlineSceneNow is what the outline is taken from now.
func outlineSceneNow(frozen string, playing bool) OutlineScene {
	mode := run.selectedMode
	return OutlineScene{Model: mode, Words: ftext.str, Frozen: frozen, Playing: playing,
		Knob: func(id string) float64 {
			for _, p := range attractorParams[mode] {
				if p.ID == id {
					return float64(*p.Value)
				}
			}
			return 0
		}}
}

// show has FREEZE and the field beside it say what there is to freeze, or why
// there is nothing.
func (o *keysOutline) show(field js.Value) {
	why, word, dead := "", "model", false
	switch {
	case o.press != nil:
		why, word = o.press.Error(), "no figure"
	case o.scene.Frozen != "" && o.source.Err != nil:
		why = o.source.Err.Error()
	case o.source.Err != nil:
		why, word, dead = o.source.Err.Error(), "none", !OutlineFreezes(o.scene.Model)
		if !dead {
			word = "a chord"
		}
	}
	frozen := o.scene.Frozen != ""
	if synth.Shape == keysynth.ShapeFrozen {
		frozen, dead = keysFrozen.sound != nil, false
		if why = ""; o.press != nil {
			why = o.press.Error()
		}
		word = "sound"
	}
	shown := why + "|" + word
	if frozen {
		shown += "|frozen"
	}
	if shown == o.shown {
		return
	}
	o.shown = shown
	sw := dom.Doc.Call("getElementById", OutlineFreezeID)
	sw.Set("checked", frozen)
	sw.Set("disabled", dead && !frozen)
	field.Set("placeholder", word)
	if why != "" {
		why = "\n\n" + docf("syn-outl-why", "why", why)
	}
	field.Set("title", doc(OutlineFrozenID)+why)
	sw.Get("parentNode").Set("title", doc(OutlineFreezeID)+why)
}

// outlineFrozenSet puts code in the field, as a hand would.
func outlineFrozenSet(code string) {
	field := dom.Doc.Call("getElementById", OutlineFrozenID)
	field.Set("value", code)
	dom.Fire(field, "change")
}

// outlineFreezePress is a press of FREEZE.
func outlineFreezePress() {
	o := &keysLines
	field := dom.Doc.Call("getElementById", OutlineFrozenID)
	if synth.Shape == keysynth.ShapeFrozen {
		o.press, o.shown = keysFrozen.press(), ""
		if keysFrozen.sound != nil && synth.Wave == 0 && synth.Wav2 == 0 {
			setSelect("syn-preset", keysynth.ShapeFrozen)
		}
		o.show(field)
		return
	}
	scene := outlineSceneNow(field.Get("value").String(), synth.Shape == keysynth.ShapeOutline)
	p := o.source.Press(scene, func() (*outline.Cycle, error) {
		c, _, err := outlineSounding(scene.Model)
		return c, err
	}, synth.Wave == 0 && synth.Wav2 == 0)
	o.press, o.shown = p.Err, ""
	for _, kv := range p.Set {
		if kv[0] == OutlineFrozenID {
			outlineFrozenSet(kv[1])
			continue
		}
		setSelect(kv[0], kv[1])
	}
	o.scene.Frozen = field.Get("value").String()
	o.show(field) // the switch, which the press turned, as it is
}

// outlineSounding is the closed figure model mode draws of the sound now.
func outlineSounding(mode string) (*outline.Cycle, outline.Closing, error) {
	switch mode {
	case "quad":
		return OutlineFreeze(mode, quadEmb.QuadEmbedding, nil, nil, AudioOptions{})
	case "soundtube":
		return OutlineFreeze(mode, surfaceModes[mode].figure, nil, nil, AudioOptions{})
	}
	l, r := make([]float32, OutlineHeardSamples+8192), make([]float32, OutlineHeardSamples+8192)
	cursor := max(tap.head()-len(l), 0)
	n := tap.readStereo(&cursor, l, r)
	return OutlineFreeze(mode, nil, l[:n], r[:n], AudioOptions{
		SampleRate: takensSourceRate(), Tau: emb.tau, Chan: emb.chanF, Dim: emb.dimF, Axes: emb.axesF, Angle: emb.proj.Angle,
	})
}

// synthOutlineCell puts the frozen outline and FREEZE in SHP's cell.
func synthOutlineCell(cell, top js.Value) {
	cell.Get("classList").Call("add", "syn-prst")
	field := dom.Doc.Call("createElement", "input")
	field.Set("type", "text")
	field.Set("id", OutlineFrozenID)
	field.Set("className", "stext-in")
	field.Set("maxLength", outline.CodeLettersMost)
	field.Set("placeholder", "model")
	field.Set("title", doc(OutlineFrozenID))
	field.Set("spellcheck", false)
	field.Call("setAttribute", "data-no-drag", "")
	top.Call("appendChild", field)
	row := dom.Doc.Call("createElement", "label")
	row.Set("className", "grp syn-prst-btns syn-frz")
	row.Set("title", doc(OutlineFreezeID))
	sw := dom.Doc.Call("createElement", "input")
	sw.Set("type", "checkbox")
	sw.Set("className", "sw")
	sw.Set("id", OutlineFreezeID)
	dom.On(sw, "change", func(js.Value, []js.Value) any {
		outlineFreezePress()
		return nil
	})
	name := dom.Doc.Call("createElement", "span")
	name.Set("className", "btn-lbl")
	name.Set("textContent", "Freeze")
	row.Call("append", sw, name)
	cell.Call("appendChild", row)
}

// synthOutlineAdopt puts the frozen outline in links and SHP's reset.
func synthOutlineAdopt() {
	adoptDescControl(ControlDesc{ID: OutlineFrozenID, Label: "outline", IsText: true, PermaKey: "yol", ResetID: "rst-" + OutlineShapeID})
}

// fanTurn is a fan's place for a note that has a left and a right of its own:
// the figure they draw turned about its middle, which is where a panner puts
// a note that has none. It answers what sets the turn, as a panner's pan.
func fanTurn(ctx, from, to js.Value) (pan js.Value) {
	const points = 1025
	pan = ctx.Call("createGain")
	split, merge := ctx.Call("createChannelSplitter", 2), ctx.Call("createChannelMerger", 2)
	from.Call("connect", split)
	merge.Call("connect", to)
	for i, wave := range []func(float64) float64{math.Cos, math.Sin} {
		curve := make([]float32, points)
		for j := range curve {
			// A pan of 1 is an eighth of a turn, to the right. 3 dB down, as
			// a panner is.
			curve[j] = float32(wave(-(2*float64(j)/(points-1)-1)*math.Pi/4) / math.Sqrt2)
		}
		shape := ctx.Call("createWaveShaper")
		shape.Set("curve", float32ArrayOf(curve))
		pan.Call("connect", shape)
		for side := range 2 {
			g := ctx.Call("createGain")
			g.Get("gain").Set("value", 0)
			at := shape
			if i == 1 && side == 0 {
				// The left goes to the right the other way round.
				at = ctx.Call("createGain")
				at.Get("gain").Set("value", -1)
				shape.Call("connect", at)
			}
			at.Call("connect", g.Get("gain"))
			split.Call("connect", g, side)
			g.Call("connect", merge, 0, (side+i)%2)
		}
	}
	return pan
}
