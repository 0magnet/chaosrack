//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// A MIDI keyboard plays the Keys: a note at its velocity, held until it is let
// go, and past that while the pedal is down.
func TestAMIDIKeyboardPlaysTheKeys(t *testing.T) {
	k, ctx := restrikeKeys(t, keysynth.RestrikeCut, 0)
	oldKeys, oldCtx, oldOn, oldMode := keys, sharedAudioCtx, midiOn, run.selectedMode
	oldDoc := dom.Doc
	dom.Doc = js.Global().Get("Function").New(`return { getElementById: () => ({ value: "60" }) }`).Invoke()
	t.Cleanup(func() {
		dom.Doc = oldDoc
		keys, sharedAudioCtx, midiOn, run.selectedMode = oldKeys, oldCtx, oldOn, oldMode
		delete(audioCtxUsers, "keys")
	})
	ctx.Set("resume", js.Global().Get("Function").New())
	keys, sharedAudioCtx, midiOn = *k, ctx, true
	sent := func(b ...any) { midiHandle(js.Null(), []js.Value{js.ValueOf(map[string]any{"data": b})}) }

	sent(0x90, 60, 100)
	v := keys.voices[60]
	if v == nil {
		t.Fatal("a note on sounds nothing")
	}
	if want := keysynth.VelocityGain(100); math.Abs(v.level-want) > 1e-9 {
		t.Errorf("velocity 100 sounds at %.3f, want %.3f", v.level, want)
	}
	if run.selectedMode != oldMode {
		t.Error("a note changed the model")
	}
	sent(0x80, 60, 0)
	if !v.released {
		t.Error("the note off left it sounding")
	}

	sent(0xB0, 64, 127)
	sent(0x92, 62, 50)
	sent(0x92, 62, 0) // a note off as many keyboards send it
	first := keys.voices[62]
	if first == nil || first.released {
		t.Fatal("the pedal did not keep the note")
	}
	sent(0x92, 62, 90)
	if w := keys.voices[62]; w == nil || w == first || !first.released {
		t.Error("a kept note is not struck again")
	}
	sent(0xB0, 64, 0)
	if w := keys.voices[62]; w == nil || w.released {
		t.Error("the pedal up let go of a key still down")
	}
	sent(0x92, 62, 0)
	sent(0xB0, 64, 127)
	sent(0x90, 65, 64)
	sent(0x80, 65, 64)
	sent(0xB0, 64, 0)
	if len(keys.voices) != 0 {
		t.Errorf("%d notes left after every key and the pedal are up", len(keys.voices))
	}
	sent(0x90, 5, 64)
	if len(keys.voices) != 0 {
		t.Error("a note under the piano's lowest was struck")
	}
}
