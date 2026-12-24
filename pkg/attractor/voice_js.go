//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Voice module, beside Wander: how the Synth bay's notes answer the hand,
// and what is done to them after the bay has made them.

// voiceCells are its controls, three to a column.
var voiceCells = []any{
	synthKnob{id: "syn-glid", label: "glid", min: 0, max: 2, step: 0.01, key: "ygl", help: doc("syn-glid")},
	synthKnob{id: "syn-bend", label: "bend", min: -12, max: 12, step: 0.01, key: "ybn", signed: true, help: doc("syn-bend"),
		then: hand.bendSet},
	synthKnob{id: "syn-tch", label: "tch", min: 0, max: 1, step: 0.01, key: "ytc", help: doc("syn-tch")},
	synthSelect{id: "syn-att", label: "aftr", def: keysynth.PressVibrato, key: "yat", help: doc("syn-att"), opts: pressDestOpts(),
		apply: func(v string) { synth.Expression.Press.Dest = v; lfo.update() }},
	synthKnob{id: "syn-atd", label: "a dpth", min: -1, max: 1, step: 0.01, key: "yad", signed: true, help: doc("syn-atd"),
		then: func(float64) { lfo.update() }},
}

func pressDestOpts() []synthOpt {
	out := make([]synthOpt, len(keysynth.PressDests))
	for i, d := range keysynth.PressDests {
		out[i] = synthOpt{d, keysynth.PressDestLabels[i], doc("syn-att=" + d)}
	}
	return out
}

// buildVoiceModule puts the module in parent before before.
func buildVoiceModule(parent, before js.Value) {
	mod, row := newCellModule("voice-module", "Voice", doc("voice"))
	parent.Call("insertBefore", mod, before)
	synthCellsBuild(row, voiceCells)
}
