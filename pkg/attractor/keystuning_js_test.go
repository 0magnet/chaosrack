//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// tuningKeys is restrikeKeys with a detune on every source and the tuning n.
func tuningKeys(t *testing.T, n keysynth.Tuning) (*keyboard, js.Value) {
	t.Helper()
	k, _ := restrikeKeys(t, keysynth.RestrikePiano, 0)
	src := strings.ReplaceAll(fakeRestrikeAudioJS, "start() {}", "detune: param(0), start() {}")
	ctx := js.Global().Get("Function").New(src).Invoke()
	k.master = ctx.Call("createGain")
	k.master.Set("context", ctx)
	synth.Tuning = n
	return k, ctx
}

// detuneCalls is what was asked of the note's sources' detune, the same of
// every one of them, as JSON.
func detuneCalls(t *testing.T, v *keyVoice) string {
	t.Helper()
	text := ""
	for i, s := range v.srcs {
		c := js.Global().Get("JSON").Call("stringify", s.Get("detune").Get("calls")).String()
		if i > 0 && c != text {
			t.Fatalf("source %d is given %s, the first %s", i, c, text)
		}
		text = c
	}
	return text
}

// At TUNE 0 nothing is asked of any source's detune, so a note is what it
// was before there was a tuning.
func TestTuningAtZeroLeavesTheSources(t *testing.T) {
	k, ctx := tuningKeys(t, keysynth.Tuning{Scale: keysynth.TuningJust5, Root: keysynth.TuningChord})
	a := k.strike(ctx, 64, 0, 1)
	b := k.strike(ctx, 60, 0.1, 1)
	k.retune()
	for _, v := range []*keyVoice{a, b} {
		if c := detuneCalls(t, v); c != "[]" {
			t.Errorf("note %d: %s", v.midi, c)
		}
	}
}

// A lower note struck glides the held one to its ratio in a ramp, the note
// let go is left, and the knob moves the held ones.
func TestTuningGlidesHeldNotesOnThePage(t *testing.T) {
	n := keysynth.Tuning{Amount: 1, Scale: keysynth.TuningJust5, Root: keysynth.TuningChord}
	k, ctx := tuningKeys(t, n)
	third, gone := k.strike(ctx, 64, 0, 1), k.strike(ctx, 67, 0, 1)
	gone.release(0.5, false)
	before := detuneCalls(t, gone)
	ctx.Set("currentTime", 1)
	k.strike(ctx, 60, 1, 1)
	if got := detuneCalls(t, gone); got != before {
		t.Errorf("the note let go is given %s after %s", got, before)
	}
	calls := third.srcs[0].Get("detune").Get("calls")
	last := calls.Index(calls.Length() - 1)
	if last.Index(0).String() != "linearRampToValueAtTime" ||
		math.Abs(last.Index(1).Float()-n.Cents(64, 60)) > 1e-9 ||
		math.Abs(last.Index(2).Float()-1-keysynth.TuningGlideSeconds) > 1e-9 {
		t.Errorf("the third over the new root is given %s", detuneCalls(t, third))
	}
	detuneCalls(t, third)
	ctx.Set("currentTime", 2)
	synth.Tuning.Amount = 0
	k.retune()
	last = calls.Index(calls.Length() - 1)
	if last.Index(0).String() != "linearRampToValueAtTime" || last.Index(1).Float() != 0 {
		t.Errorf("back at 0 the third is given %s", detuneCalls(t, third))
	}
}
