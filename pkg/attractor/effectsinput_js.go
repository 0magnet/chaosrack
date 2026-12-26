//go:build js && wasm && !canvasonly

package attractor

// effectsInputCore is effectsInput on left and right: a filter, an echo or the
// reverb would keep a sample of a song that is no number until the page goes.
const effectsInputCore = `class {
  constructor(o) { this.most = o.most; }
  run(inL, inR, outL, outR) { this.side(inL, outL); this.side(inR, outR); }
  side(x, y) {
    for (let i = 0; i < y.length; i++) {
      const v = Math.min(Math.max(x[i], -this.most), this.most);
      y[i] = v === v ? v : 0;
    }
  }
}`

var effectsInputKind = keysInsertKind{
	name: "chaosrack-effects-input", core: effectsInputCore,
	options: func(float64) map[string]any { return map[string]any{"most": effectsInputMost} },
}

// effectsInputInsert is it in the way of source, where a song may be in that.
func effectsInputInsert(source string) keysInsert {
	return keysInsert{
		kind: &effectsInputKind, used: func() bool { return source == EffectsRadio || source == EffectsAll },
		targets: func(float64) map[string]any { return map[string]any{} },
	}
}
