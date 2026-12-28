//go:build js && wasm && !canvasonly

package attractor

import (
	"fmt"
	"math"
	"slices"
	"syscall/js"
	"time"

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
	// next is what waits for that, and nextTo what MORPH then goes to.
	next, nextTo *outline.Cycle
	waiting      bool
	turn         [3][3]float64
	notes        []*keyOutline
	press        error // why the last press of FREEZE took nothing
	shown        string
	last         float64 // when it was last looked at, in milliseconds
}

// keysOutlineSet is one outline as the notes play it.
type keysOutlineSet struct {
	loud  outline.Loudness
	note  float64
	waves [3]js.Value    // its axes, as periodic waves
	mix   [2][3]js.Value // the six numbers, constant sources
	extra int            // how many more sources than a plain wave a note's is
	// pair is nil for one outline. With two, to and toNote are the second's, and
	// the six numbers are the turn alone, which ways levels (keysmorph_js.go).
	pair   *outline.PairLoudness
	to     [3]js.Value
	toNote float64
	turn   [3][3]float64
	ways   map[*synthSway]*keysOutlineWay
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
	began  float64 // the audio time they start at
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
		s.take(ctx, nil, nil)
	}
	o.next, o.nextTo = o.source.Ends()
	o.waiting = true
	o.move(ctx.Get("currentTime").Float())
}

// keysOutlineExtra is how many more sources than a plain wave a note's is, to
// being what MORPH goes to. An axis with nothing on it needs none there.
func keysOutlineExtra(to *outline.Cycle) int {
	n := keysOutlineCost
	for axis := range 3 {
		if to != nil && !to.AxisSilent(axis) {
			n++
		}
	}
	return n
}

// extra is that for a note struck now.
func (o *keysOutline) extra() int {
	_, to := o.source.Ends()
	return keysOutlineExtra(to)
}

// take has the set play c, or nothing for nil, and MORPH go to to.
func (s *keysOutlineSet) take(ctx js.Value, c, to *outline.Cycle) {
	s.waysLeave()
	s.loud, s.note = outline.Loudness{}, 1
	s.pair, s.to, s.toNote, s.extra = nil, [3]js.Value{}, 1, keysOutlineExtra(to)
	if c != nil && to != nil {
		s.pair, s.toNote = outline.NewPairLoudness(c, to), float64(max(to.Note, 1))
		for axis := range s.to {
			if !to.AxisSilent(axis) {
				s.to[axis] = axisWave(ctx, to, axis)
			}
		}
	}
	if c == nil {
		c = &outline.Cycle{Note: 1, Harmonics: make([][3]complex128, 1)}
	} else {
		s.loud, s.note = c.Loudness(), float64(max(c.Note, 1))
	}
	for axis := range s.waves {
		s.waves[axis] = axisWave(ctx, c, axis)
	}
}

// axisWave is c along axis as a periodic wave.
func axisWave(ctx js.Value, c *outline.Cycle, axis int) js.Value {
	re, im := make([]float32, len(c.Harmonics)+1), make([]float32, len(c.Harmonics)+1)
	for k, h := range c.Harmonics {
		re[k+1], im[k+1] = float32(real(h[axis])), float32(-imag(h[axis]))
	}
	return ctx.Call("createPeriodicWave", float32ArrayOf(re), float32ArrayOf(im), map[string]any{"disableNormalization": true})
}

// turnTo has the set heard turned by turn from audio time t.
func (s *keysOutlineSet) turnTo(turn [3][3]float64, t, glide float64) {
	s.turn = turn
	if s.pair == nil {
		s.mixTo(s.loud.Mix(turn), t, glide)
		return
	}
	s.mixTo(s.pair.Turned(turn), t, glide)
	seen := s.pair.Seen(turn)
	for _, w := range s.ways {
		for i, g := range w.seen {
			g.Get("gain").Call("setTargetAtTime", seen[i], t, glide)
		}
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
	began := time.Now()
	was := &o.sets[o.live]
	o.live = 1 - o.live
	s := &o.sets[o.live]
	s.take(o.ctx, o.next, o.nextTo)
	s.turn = o.turn
	live := o.notes[:0]
	for _, n := range o.notes {
		if n.voice.end <= now {
			continue
		}
		live = append(live, n)
		n.leave()
		n.was = n.now
		n.voice.cost += s.extra - was.extra
		n.build(o.ctx, s)
		if slices.ContainsFunc(n.was.oscs, n.voice.watched.Equal) {
			n.voice.endWatch(n.now.oscs[0]) // the note goes on past the ones that stop
		}
		n.follow(o.ctx)
	}
	clear(o.notes[len(live):])
	o.notes = live
	// That took a while. Only now is it known what is still to come.
	now = max(o.ctx.Get("currentTime").Float(), now+time.Since(began).Seconds())
	lead := now + keysOutlineLead
	from := lead
	for _, n := range live {
		at := lead
		if was.pair != nil || s.pair != nil {
			at = n.onward(was.note, lead)
		}
		n.begin(at)
		from = max(from, at)
	}
	for _, n := range live {
		for _, osc := range n.was.oscs {
			osc.Call("stop", min(from-lead+now+keysOutlineQuiet, n.voice.end))
		}
	}
	was.mixTo(outline.Mix{}, from, keysOutlineFade)
	s.turnTo(o.turn, from, keysOutlineFade)
	o.from, o.quiet = from, from+keysOutlineQuiet
}

// onward is when the note, having played an outline of the given note, is next
// at its beginning after audio time at: one that takes over there goes on
// without a dip. With its pitch on the move that is not known, and it is at.
func (n *keyOutline) onward(note, at float64) float64 {
	v := n.voice
	began := max(n.was.began, v.start)
	cents := v.tuning.Cents(began)
	if began >= at || v.slide.Truthy() || v.bend.Truthy() || v.sway.moves(keysynth.LFODestPitch) || cents != v.tuning.Cents(at) {
		return at
	}
	once := note / (n.hz * keysynth.CentsRatio(cents))
	if once > keysOutlineWait {
		return at
	}
	return began + math.Ceil((at-began)/once)*once
}

// keysOutlineWait is the longest a change over waits for that, in seconds.
const keysOutlineWait = 0.08

// keysOutlineLead is how far ahead new oscillators are set to start, so that a
// note's three all do on the same sample.
const keysOutlineLead = 0.01

// build has the wave ready to play set s.
func (n *keyOutline) build(ctx js.Value, s *keysOutlineSet) {
	v := n.voice
	p := &n.now
	*p = keyOutlineOscs{}
	if s.pair == nil {
		n.playCurve(ctx, &s.waves, &s.mix, s.note)
	} else {
		w := s.way(ctx, v.sway)
		n.playCurve(ctx, &s.waves, &w.ends[0], s.note)
		n.playCurve(ctx, &s.to, &w.ends[1], s.toNote)
	}
	v.srcs = append(v.srcs, p.oscs...)
	v.mods = append(v.mods, p.routes...) // swayLeave lets go of them
}

// begin has the wave play what is built from audio time t0 on. Nothing comes
// between one start and the next: apart, two curves would undo each other.
func (n *keyOutline) begin(t0 float64) {
	n.now.began = max(t0, n.voice.start)
	for _, osc := range n.now.oscs {
		osc.Call("start", n.now.began)
	}
	if n.voice.released {
		for _, osc := range n.now.oscs {
			osc.Call("stop", n.voice.end)
		}
	}
}

// playCurve has the wave play one curve through mix: an oscillator an axis.
func (n *keyOutline) playCurve(ctx js.Value, waves *[3]js.Value, mix *[2][3]js.Value, note float64) {
	p := &n.now
	for axis, wave := range waves {
		if !wave.Truthy() {
			continue
		}
		osc := ctx.Call("createOscillator")
		osc.Call("setPeriodicWave", wave)
		osc.Get("frequency").Set("value", n.hz/note)
		for side := range mix {
			g := ctx.Call("createGain")
			g.Get("gain").Set("value", 0)
			mix[side][axis].Call("connect", g.Get("gain"))
			p.routes = append(p.routes, swayWire{mix[side][axis], g.Get("gain")})
			osc.Call("connect", g)
			g.Call("connect", n.out, 0, side)
			p.gains = append(p.gains, g)
		}
		p.oscs = append(p.oscs, osc)
	}
}

// follow has the oscillators just made bend and shake as the note's others do.
func (n *keyOutline) follow(ctx js.Value) {
	v := n.voice
	for _, osc := range n.now.oscs {
		tuneSource(osc, v.tuning.Glides())
		v.follows(v.slide, []js.Value{osc})
		v.follows(v.bend, []js.Value{osc})
		if v.sway.moves(keysynth.LFODestPitch) {
			v.mods = append(v.mods, v.sway.cents(ctx, keysynth.LFODestPitch, osc.Get("detune"))...)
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

// strikeAt is when a note to be struck at audio time t0 is. One with two
// outlines is struck a little ahead, so that both begin on the same sample.
func (o *keysOutline) strikeAt(ctx js.Value, t0 float64) float64 {
	if _, to := o.source.Ends(); to == nil {
		return t0
	}
	return max(t0, ctx.Get("currentTime").Float()+keysOutlineLead)
}

// start is a wave of the note v at hz from audio time t0, its left and right
// on one node.
func (o *keysOutline) start(ctx js.Value, v *keyVoice, hz, t0 float64) js.Value {
	o.ensure(ctx)
	n := &keyOutline{voice: v, hz: hz, out: ctx.Call("createChannelMerger", 2)}
	n.build(ctx, &o.sets[o.live])
	n.begin(t0)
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
	o.sets[o.live].turnTo(turn, max(now, o.from), keysOutlineTurn)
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
		o.next, o.nextTo = o.source.Ends()
		o.waiting = true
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
	return OutlineScene{Model: mode, Words: ftext.str, Frozen: frozen, Playing: playing, Morphing: keysLines.morphing(),
		Knob: func(id string) float64 {
			for _, p := range attractorParams[mode] {
				if p.ID == id {
					return float64(*p.Value)
				}
			}
			return 0
		}}
}

// show has the FREEZE switches and the field over them say what there is to
// freeze, or why there is nothing.
func (o *keysOutline) show(field js.Value) {
	why, word, dead := "", "model", false
	from, to := outline.CodeSplit(o.scene.Frozen)
	switch {
	case o.press != nil:
		why, word = o.press.Error(), "no figure"
	case from != "" && o.source.Err != nil:
		why = o.source.Err.Error()
	case to != "" && o.source.to.Err != nil:
		why = o.source.to.Err.Error()
	case o.source.Err != nil:
		why, word, dead = o.source.Err.Error(), "none", !OutlineFreezes(o.scene.Model)
		if !dead {
			word = "a chord"
		}
	}
	frozen, frozenTo, deadTo := from != "", to != "", dead
	if synth.Shape == keysynth.ShapeFrozen {
		frozen, dead = keysFrozen.sound != nil, false
		frozenTo, deadTo = false, true
		if why = ""; o.press != nil {
			why = o.press.Error()
		}
		word = "sound"
	}
	shown := fmt.Sprint(why, "|", word, frozen, frozenTo, dead, deadTo)
	if shown == o.shown {
		return
	}
	o.shown = shown
	field.Set("placeholder", word)
	if why != "" {
		why = "\n\n" + docf("syn-outl-why", "why", why)
	}
	field.Set("title", doc(OutlineFrozenID)+why)
	for _, s := range []struct {
		id           string
		frozen, dead bool
	}{{OutlineFreezeID, frozen, dead}, {OutlineFreezeToID, frozenTo, deadTo}} {
		sw := dom.Doc.Call("getElementById", s.id)
		sw.Set("checked", s.frozen)
		sw.Set("disabled", s.dead && !s.frozen)
		sw.Get("parentNode").Set("title", doc(s.id)+why)
	}
}

// outlineFrozenSet puts code in the field, as a hand would.
func outlineFrozenSet(code string) {
	field := dom.Doc.Call("getElementById", OutlineFrozenID)
	field.Set("value", code)
	dom.Fire(field, "change")
}

// outlineFreezePress is a press of the FREEZE switch id.
func outlineFreezePress(id string) {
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
	p := o.source.Press(id, scene, func() (*outline.Cycle, error) {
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

// synthOutlineCell puts the frozen outlines and their FREEZE switches in SHP's
// cell.
func synthOutlineCell(cell, top js.Value) {
	cell.Get("classList").Call("add", "syn-prst")
	field := dom.Doc.Call("createElement", "input")
	field.Set("type", "text")
	field.Set("id", OutlineFrozenID)
	field.Set("className", "stext-in")
	field.Set("maxLength", outline.CodeTextMost)
	field.Set("placeholder", "model")
	field.Set("title", doc(OutlineFrozenID))
	field.Set("spellcheck", false)
	field.Call("setAttribute", "data-no-drag", "")
	top.Call("appendChild", field)
	row := moduleEl("span", "syn-prst-btns", "")
	for _, s := range [][2]string{{OutlineFreezeID, "Freeze"}, {OutlineFreezeToID, "B"}} {
		label := moduleEl("label", "grp syn-frz", doc(s[0]))
		sw := moduleEl("input", "sw", "")
		sw.Set("type", "checkbox")
		sw.Set("id", s[0])
		dom.On(sw, "change", func(js.Value, []js.Value) any {
			outlineFreezePress(s[0])
			return nil
		})
		name := moduleEl("span", "btn-lbl", "")
		name.Set("textContent", s[1])
		label.Call("append", sw, name)
		row.Call("appendChild", label)
	}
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
