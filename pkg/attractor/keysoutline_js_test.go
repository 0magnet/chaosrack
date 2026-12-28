//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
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

// The first key pressed makes the outline's sources, and only then is it known
// how the model is turned: the turn must not be over before it begins.
func TestTheFirstOutlineNoteIsHeardOnAStillModel(t *testing.T) {
	_, ctx := restrikeKeys(t, keysynth.RestrikePiano, 0)
	js.Global().Get("Function").New("ctx", `const gain = ctx.createGain;
ctx.createConstantSource = () => ({ offset: gain().gain, start() {} });
ctx.createPeriodicWave = () => ({});`).Invoke(ctx)
	var o keysOutline
	o.source.Cycle = &outline.Cycle{Note: 1, Harmonics: [][3]complex128{{1, -1i, 0}}}
	o.ensure(ctx)
	o.turnTo(outline.Facing, 0.002)
	calls := o.sets[o.live].mix[0][0].Get("offset").Get("calls")
	last := calls.Index(calls.Length() - 1)
	for i := range calls.Length() {
		if c := calls.Index(i); c.Index(0).String() == "setTargetAtTime" && c.Index(2).Float() > last.Index(2).Float() {
			t.Errorf("it goes to %v at %v, after the turn at %v", c.Index(1).Float(), c.Index(2).Float(), last.Index(2).Float())
		}
	}
	if last.Index(1).Float() == 0 {
		t.Error("the turn leaves it silent")
	}
}

// With two outlines a note runs an oscillator for each axis that has anything
// on it, all from one moment, counts them, and lets go of them all.
func TestANoteBetweenTwoOutlinesRunsBoth(t *testing.T) {
	k, ctx := restrikeKeys(t, keysynth.RestrikePiano, 0)
	old := keysLines
	t.Cleanup(func() { keysLines = old })
	keysLines = keysOutline{}
	js.Global().Get("Function").New("ctx", `const node = { connect() { ctx.fed = (ctx.fed || 0) + 1; }, disconnect() { ctx.fed--; } };
const gain = ctx.createGain;
ctx.createConstantSource = () => ({ ...node, context: ctx, offset: gain().gain, start() {} });
ctx.createChannelMerger = () => ({ connect() {} });
ctx.createWaveShaper = () => ({ ...node });
ctx.createPeriodicWave = () => ({});
const osc = ctx.createOscillator;
ctx.createOscillator = () => { ctx.currentTime += ctx.slow || 0; return Object.assign(osc(), { detune: gain().gain,
	start(t) { this.startAt = t; if (t < ctx.currentTime) ctx.late = true; },
	stop(t) { if (this.startAt === undefined) throw new Error("stopped before it starts"); this.stopAt = t; } }); };
ctx.createGain = () => Object.assign(gain(), node, { context: ctx });`).Invoke(ctx)
	synth.Str, synth.Nse, synth.Wave, synth.Shape, synth.Morph = 0, 0, 1, keysynth.ShapeOutline, 0.5
	t.Cleanup(func() { synth.Morph = 0; lfo = synthSway{} })
	circle := &outline.Cycle{Note: 1, Harmonics: [][3]complex128{{1, -1i, 0}}}
	keysLines.source.outlineEnd.Cycle, keysLines.source.to.Cycle, keysLines.source.near = circle, circle, circle

	v := k.strike(ctx, 60, 0, 1)
	if n := len(v.srcs); n != 5 {
		t.Errorf("a note runs %d oscillators, want three and the flat one's two", n)
	}
	if v.cost != 6 {
		t.Errorf("it counts as %d sources", v.cost)
	}
	ctx.Set("currentTime", 1)
	keysLines.next, keysLines.nextTo, keysLines.waiting = circle, nil, true
	keysLines.move(1)
	if v.cost != 4 || len(v.srcs) != 8 {
		t.Errorf("back to one it counts as %d, with %d still there", v.cost, len(v.srcs))
	}
	// It goes on where it was: a whole number of turns after its beginning.
	turns := (keysLines.notes[0].now.began - v.start) * keysynth.Hz(60)
	if off := turns - math.Round(turns); math.Abs(off) > 1e-6 || keysLines.from < 1 {
		t.Errorf("the one alone begins %v turns on", turns)
	}
	for _, n := range keysLines.notes {
		n.leave()
	}
	if len(v.srcs) != 3 {
		t.Errorf("%d oscillators are left, want the first outline's", len(v.srcs))
	}

	// On a slow machine too the two begin together, and not in the past.
	ctx.Set("currentTime", 2)
	ctx.Set("slow", 0.005)
	ctx.Set("late", false)
	v.released, v.end = true, 3
	keysLines.next, keysLines.nextTo, keysLines.waiting = circle, circle, true
	keysLines.move(2)
	oscs := keysLines.notes[0].now.oscs
	for _, o := range oscs {
		if o.Get("startAt").Float() != oscs[0].Get("startAt").Float() || o.Get("stopAt").Float() != 3 {
			t.Errorf("one begins at %v, another at %v", o.Get("startAt"), oscs[0].Get("startAt"))
		}
	}
	if len(oscs) != 5 || ctx.Get("late").Bool() {
		t.Errorf("of %d some were to begin in the past", len(oscs))
	}
}
