//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// A note on the outline wave runs three oscillators, not a second silent set
// beside them, and once another outline has taken over the first set is gone.
func TestAnOutlineNoteRunsOneSetOfOscillators(t *testing.T) {
	k, ctx := restrikeKeys(t, keysynth.RestrikePiano, 0)
	old := keysLines
	t.Cleanup(func() { keysLines = old })
	keysLines = keysOutline{}
	extra := `ctx.createConstantSource = () => ({ offset: ctx.createGain().gain, start() {}, connect() { ctx.fed = (ctx.fed || 0) + 1; }, disconnect() { ctx.fed--; } });
ctx.createChannelMerger = () => ({ connect() {} });
ctx.createPeriodicWave = () => ({});
const osc = ctx.createOscillator;
ctx.createOscillator = () => Object.assign(osc(), { detune: ctx.createGain().gain });
const gain = ctx.createGain;
ctx.createGain = () => Object.assign(gain(), { disconnect() {} });`
	js.Global().Get("Function").New("ctx", extra).Invoke(ctx)
	synth.Str, synth.Nse, synth.Wave, synth.Shape = 0, 0, 1, keysynth.ShapeOutline
	circle := &outline.Cycle{Note: 1, Harmonics: [][3]complex128{{1, -1i, 0}}}
	keysLines.source.Cycle = circle

	v := k.strike(ctx, 60, 0, 1)
	if n := len(v.srcs); n != 3 {
		t.Errorf("a note runs %d sources, want an oscillator an axis", n)
	}
	first := v.srcs[0]
	ctx.Set("currentTime", 1)
	keysLines.next, keysLines.waiting = circle, true
	keysLines.move(1)
	if n := len(v.srcs); n != 6 {
		t.Fatalf("%d sources while one outline takes over from another, want both sets", n)
	}
	if at := first.Get("stopAt"); !at.Truthy() || at.Float() < 1.05 || at.Float() > 1.5 {
		t.Errorf("the first set stops at %v, want once it is silent", at)
	}
	if first.Get("onended").Truthy() || !v.srcs[3].Get("onended").Truthy() {
		t.Error("the note is taken off when its first outline's oscillators stop, and not when its new ones do")
	}
	v.release(1.02, false)
	for _, s := range v.srcs[3:] {
		if got := s.Get("stopAt").Float(); got != v.end {
			t.Errorf("a new oscillator stops at %v, the note ends at %v", got, v.end)
		}
	}
	for _, n := range keysLines.notes {
		n.leave()
	}
	if n, fed := len(v.srcs), ctx.Get("fed").Int(); n != 3 || fed != 6 {
		t.Errorf("after the change %d sources and %d gains, want 3 and 6", n, fed)
	}
}
