//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/midicontrol"
)

// handKeys is a keyboard on a context whose constant sources count what they
// move.
func handKeys(t *testing.T) (*keyboard, js.Value) {
	t.Helper()
	k, _ := restrikeKeys(t, keysynth.RestrikePiano, 0)
	src := strings.Replace(fakeRestrikeAudioJS, "frequency: param(440)", "frequency: param(440), detune: param(0)", 1)
	src = strings.Replace(src, "return ctx;", `
ctx.createConstantSource = () => ({ context: ctx, offset: param(1), start() {}, stop() {}, moved: 0, connect() { this.moved++; }, disconnect() { this.moved--; } });
return ctx;`, 1)
	ctx := js.Global().Get("Function").New(src).Invoke()
	k.master, k.ctx = ctx.Call("createGain"), ctx
	oldHand, oldLFO, oldCtx, oldKeys := hand, lfo, sharedAudioCtx, keys
	t.Cleanup(func() { hand, lfo, sharedAudioCtx, keys = oldHand, oldLFO, oldCtx, oldKeys })
	hand, lfo, sharedAudioCtx = keysHand{}, synthSway{}, ctx
	return k, ctx
}

// With the hand at rest a note has nothing of it, and a bend takes in the
// notes sounding and those to come, until they stop.
func TestTheBendMovesEveryNote(t *testing.T) {
	k, ctx := handKeys(t)
	k.strike(ctx, 60, 0, 1)
	hand.bendSet(0)
	if hand.bend.Truthy() || len(k.notes[0].mods) != 0 {
		t.Fatal("a wheel at rest is in the sound")
	}
	keys = *k
	hand.bendSet(1.5)
	n := len(k.notes[0].srcs)
	if got := hand.bend.Get("moved").Int(); got != n {
		t.Errorf("the bend moves %d of the note's %d sources", got, n)
	}
	v := k.strike(ctx, 64, 0.1, 1)
	if got := hand.bend.Get("moved").Int(); got != n+len(v.srcs) {
		t.Errorf("with a second note it moves %d, want %d", got, n+len(v.srcs))
	}
	v.swayLeave()
	if got := hand.bend.Get("moved").Int(); got != n {
		t.Errorf("after the note %d are still moved, want %d", got, n)
	}
}

func TestANoteSlidesOnThePage(t *testing.T) {
	k, ctx := handKeys(t)
	synth.Expression.Glide = 0.5
	if v := k.strike(ctx, 60, 0, 1); v.slide.Truthy() {
		t.Error("the first note slides")
	}
	v := k.strike(ctx, 67, 1, 1)
	calls := v.slide.Get("offset").Get("calls")
	if got := js.Global().Get("JSON").Call("stringify", calls).String(); got != `[["setValueAtTime",-700,1],["linearRampToValueAtTime",0,1.5]]` {
		t.Errorf("the slide is %s", got)
	}
}

// Pressing a key harder moves the notes made with AFTR up, and it is the
// hardest pressed key of a MIDI keyboard that counts.
func TestPressingOnThePage(t *testing.T) {
	k, ctx := handKeys(t)
	k.strike(ctx, 60, 0, 1)
	if hand.press.Truthy() {
		t.Error("the pressure is in the sound with A DPTH at 0")
	}
	synth.Expression.Press = keysynth.SwayRoute{Dest: keysynth.LFODestPitch, Depth: 0.5}
	k.strike(ctx, 64, 0, 1)
	midiHand.Take(midicontrol.Message{Kind: midicontrol.KindKeyPressure, First: 60, Second: 50}, midiPage{})
	midiHand.Take(midicontrol.Message{Kind: midicontrol.KindKeyPressure, First: 64, Second: 114}, midiPage{})
	midiHand.Take(midicontrol.Message{Kind: midicontrol.KindKeyPressure, First: 60, Second: 76}, midiPage{})
	if hand.force != 114.0/127 || hand.press.Get("offset").Get("calls").Length() == 0 {
		t.Errorf("the pressure is %v", hand.force)
	}
	midiHand.Take(midicontrol.Message{Kind: midicontrol.KindKeyPressure, First: 64, Second: 0}, midiPage{})
	if hand.force != 76.0/127 {
		t.Errorf("with the harder key let go it is %v", hand.force)
	}
}

// The wheel's and the pressure's messages reach the hand, the drum channel's do
// not, and all notes off lets go.
func TestMIDIBendsAndPresses(t *testing.T) {
	handKeys(t)
	was := midiOn
	midiOn = true
	defer func() { midiOn = was }()
	send := func(bytes ...any) {
		midiHandle(js.Undefined(), []js.Value{js.ValueOf(map[string]any{"data": bytes})})
	}
	send(0xD0, 127)
	if hand.force != 1 {
		t.Errorf("the keyboard's pressure is %v", hand.force)
	}
	send(0xD9, 0)
	if hand.force != 1 {
		t.Error("the drums' channel moves the hand")
	}
	send(0xA0, 60, 0)
	if hand.force != 0 {
		t.Errorf("a key let go leaves %v", hand.force)
	}
}
