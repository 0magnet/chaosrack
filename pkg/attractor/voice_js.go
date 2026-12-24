//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Voice module, beside Wander: how the Synth bay's notes answer the hand,
// and what is done to them after the bay has made them.

// voiceCells are its controls, three to a column, the last column after the
// screen.
var voiceCells = []any{
	synthKnob{id: "syn-glid", label: "glid", min: 0, max: 2, step: 0.01, key: "ygl", help: doc("syn-glid")},
	synthKnob{id: "syn-bend", label: "bend", min: -12, max: 12, step: 0.01, key: "ybn", signed: true, help: doc("syn-bend"),
		then: hand.bendSet},
	synthKnob{id: "syn-tch", label: "tch", min: 0, max: 1, step: 0.01, key: "ytc", help: doc("syn-tch")},
	synthSelect{id: "syn-att", label: "aftr", def: keysynth.PressVibrato, key: "yat", help: doc("syn-att"), opts: pressDestOpts(),
		apply: func(v string) { synth.Expression.Press.Dest = v; lfo.update() }},
	synthKnob{id: "syn-atd", label: "a dpth", min: -1, max: 1, step: 0.01, key: "yad", signed: true, help: doc("syn-atd"),
		then: func(float64) { lfo.update() }},
	synthKnob{id: "syn-sync", label: "sync", min: 0, max: 36, step: 0.01, key: "ysy", help: doc("syn-sync")},
	synthKnob{id: "syn-driv", label: "drive", min: 0, max: 1, step: 0.01, key: "ydr", help: doc("syn-driv"), then: keysToneUpdate},
	synthKnob{id: "syn-fold", label: "fold", min: 0, max: 1, step: 0.01, key: "yfo", help: doc("syn-fold"), then: keysToneUpdate},
	synthKnob{id: "syn-ring", label: "ring", min: 0, max: 1, step: 0.01, key: "yrg", help: doc("syn-ring")},
	synthKnob{id: "syn-vowl", label: "vowl", min: 0, max: 1, step: 0.01, key: "yvw", help: doc("syn-vowl"), then: keysToneUpdate},
	synthKnob{id: "syn-mout", label: "mouth", min: 0, max: 1, step: 0.01, key: "ymo", help: doc("syn-mout"), then: keysToneUpdate},
	synthKnob{id: "syn-feed", label: "feed", min: 0, max: 1, step: 0.01, def: keysynth.FeedDefault, key: "yfd", help: doc("syn-feed"), then: keysToneUpdate},
}

// voiceCellsBefore is how many come before it.
const voiceCellsBefore = 9

func pressDestOpts() []synthOpt {
	out := make([]synthOpt, len(keysynth.PressDests))
	for i, d := range keysynth.PressDests {
		out[i] = synthOpt{d, keysynth.PressDestLabels[i], doc("syn-att=" + d)}
	}
	return out
}

// voiceCurve is the module's screen, the curve of the drive and the fold, and
// what it last showed.
var voiceCurve struct {
	screen     js.Value
	shown      keysynth.Voicing
	wide, high int
}

// buildVoiceModule puts the module in parent before before.
func buildVoiceModule(parent, before js.Value) {
	mod, row := newCellModule("voice-module", "Voice", doc("voice"))
	mod.Get("classList").Call("add", "keys-sect")
	parent.Call("insertBefore", mod, before)
	row.Set("className", "row keysflex")
	cells := func(of []any) {
		r := loopEl("div", "vmrow", "")
		row.Call("appendChild", r)
		synthCellsBuild(r, of)
	}
	cells(voiceCells[:voiceCellsBefore])
	body := loopEl("div", "wander-body voice-body", "")
	row.Call("appendChild", body)
	voiceCurve.screen = loopEl("canvas", "wander-screen", doc(VoiceCurveScreen))
	voiceCurve.screen.Set("id", VoiceCurveScreen)
	body.Call("appendChild", voiceCurve.screen)
	under := loopEl("div", "wander-under", "")
	body.Call("appendChild", under)
	sw := loopEl("label", "grp", doc(keysynth.FeedSwitch))
	in := loopEl("input", "sw", "")
	in.Set("type", "checkbox")
	in.Set("id", keysynth.FeedSwitch)
	sw.Call("appendChild", in)
	sw.Call("appendChild", dom.Doc.Call("createTextNode", " feedback"))
	under.Call("appendChild", sw)
	cells(voiceCells[voiceCellsBefore:])
	wireSwitch(keysynth.FeedSwitch, feed.switchSet)
}

// voiceCurveDraw draws the curve if the knobs or its size have changed.
func voiceCurveDraw() {
	c := &voiceCurve
	if !c.screen.Truthy() || !onScreen.moduleOnScreen(VoiceCurveScreen) {
		return
	}
	w, h := c.screen.Get("clientWidth").Int(), c.screen.Get("clientHeight").Int()
	if w < 8 || h < 8 || w == c.wide && h == c.high && c.shown == synth.Voicing {
		return
	}
	c.wide, c.high, c.shown = w, h, synth.Voicing
	c.screen.Set("width", w)
	c.screen.Set("height", h)
	pen := c.screen.Call("getContext", "2d")
	pen.Set("strokeStyle", wanderColor(1))
	for _, l := range VoiceCurveLines(c.shown, float64(w), float64(h)) {
		pen.Set("globalAlpha", l.Alpha)
		pen.Set("lineWidth", l.Width)
		pen.Call("beginPath")
		for _, p := range l.Points {
			pen.Call("lineTo", p[0], p[1])
		}
		pen.Call("stroke")
	}
}
