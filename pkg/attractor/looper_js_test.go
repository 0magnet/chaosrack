//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/base64"
	"math"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// loopFake is a Looper on a fake audio context, with a page of nothing.
func loopFake(t *testing.T) (*loopRack, js.Value) {
	t.Helper()
	_, ctx := restrikeKeys(t, keysynth.RestrikePiano, 0)
	doc := dom.Doc
	t.Cleanup(func() { dom.Doc = doc })
	dom.Doc = js.Global().Get("Function").New(`return {hidden: false, getElementById() { return null; }}`).Invoke()
	l := &loopRack{ctx: ctx, head: -1, hand: -1}
	for i := range l.layers {
		v := &l.layers[i]
		v.level = 1
		v.out, v.kit, v.pool.master = ctx.Call("createGain"), ctx.Call("createGain"), ctx.Call("createGain")
		v.sound = keysynth.ParamsOfState("")
		v.pool.sound, v.room.sound, v.sway.sound, v.stereo.sound = &v.sound, &v.sound, &v.sound, &v.sound
		v.pool.sway = &v.sway
	}
	return l, ctx
}

// loopSteps ticks the loop to audio time to, as its timer would.
func loopSteps(l *loopRack, ctx js.Value, to float64) {
	for now := l.now(); now < to; now += loopTick / 1000.0 {
		ctx.Set("currentTime", now)
		l.tick()
	}
	ctx.Set("currentTime", to)
}

// loopTwo is a loop of two seconds with a note at 0.5 held over the loop
// point, playing from 2 on.
func loopTwo(l *loopRack, ctx js.Value) {
	l.loop.Press(0)
	l.loop.Strike(60, 100, 1.5)
	ctx.Set("currentTime", 2)
	l.loop.Press(2)
	l.loop.Release(60, 2.5)
}

func TestLoopStartsEachNoteOnce(t *testing.T) {
	l, ctx := loopFake(t)
	loopTwo(l, ctx)
	loopSteps(l, ctx, 9.2)
	var starts []float64
	for _, n := range l.layers[0].pool.notes {
		starts = append(starts, n.start)
	}
	if len(starts) == 0 || math.Abs(starts[len(starts)-1]-7.5) > 1e-3 && math.Abs(starts[len(starts)-1]-9.5) > 1e-3 {
		t.Fatalf("notes start at %v, want one each 2 s from 3.5", starts)
	}
	last := l.layers[0].pool.notes[len(starts)-1]
	if d := last.relAt - last.start; math.Abs(d-1) > 1e-3 {
		t.Errorf("the note over the seam is held %.4f s, was played for 1", d)
	}
}

// A key let go under the sustain pedal sounds until the pedal is up, and the
// loop repeats it at that length, the loop point in the middle of it or not.
func TestLoopTakesThePedalOverTheSeam(t *testing.T) {
	for _, c := range []struct {
		what  string
		layer int
	}{{"the layer that sets the length", 0}, {"a layer over it", 1}} {
		l, ctx := loopFake(t)
		oldLoops, oldKeys, oldCtx, oldOn := loops, keys, sharedAudioCtx, midiOn
		t.Cleanup(func() {
			loops, keys, sharedAudioCtx, midiOn = oldLoops, oldKeys, oldCtx, oldOn
			delete(audioCtxUsers, "keys")
		})
		k, _ := restrikeKeys(t, keysynth.RestrikeCut, 0)
		ctx.Set("resume", js.Global().Get("Function").New())
		dom.Doc = js.Global().Get("Function").New(`return {hidden: false, getElementById: () => ({ value: "60" })}`).Invoke()
		k.ctx, k.master = ctx, ctx.Call("createGain")
		loops, keys, sharedAudioCtx, midiOn = l, *k, ctx, true
		at := func(now float64, b ...any) {
			ctx.Set("currentTime", now)
			midiHandle(js.Null(), []js.Value{js.ValueOf(map[string]any{"data": b})})
		}
		seam := 2.0 // where the loop, 2 s long, begins again
		l.loop.Press(0)
		if c.layer == 1 {
			l.loop.Pass(48, 100, 0, 0.1)
			l.loop.Press(2)
			l.loop.Press(2.1)
			seam = 4
		}
		at(seam-0.5, 0xB0, 64, 127)
		at(seam-0.4, 0x90, 60, 100)
		at(seam-0.2, 0x80, 60, 0) // the key is up, the pedal is not
		if c.layer == 0 {
			l.loop.Press(seam)
		}
		at(seam+0.6, 0xB0, 64, 0)
		notes := l.loop.Layer(c.layer).Notes
		if len(notes) != 1 {
			t.Fatalf("%s holds %d notes, want the one", c.what, len(notes))
		}
		start, dur := float64(notes[0].Start)/looper.Ticks*2, float64(notes[0].Dur)/looper.Ticks*2
		if math.Abs(start-1.6) > 1e-3 || math.Abs(dur-1) > 1e-3 {
			t.Errorf("%s: the note begins at %.3f s and lasts %.3f, want 1.6 and 1", c.what, start, dur)
		}
	}
}

func TestLoopStopAndClearLetGo(t *testing.T) {
	for _, press := range []string{looper.ControlStop, looper.ControlClear, looper.ControlUndo} {
		l, ctx := loopFake(t)
		loopTwo(l, ctx)
		loopSteps(l, ctx, 3.7) // inside the note
		l.push(press)
		for _, n := range l.layers[0].pool.notes {
			if n.start <= 3.7 && n.relAt > 3.71 {
				t.Errorf("%s: the note sounding is let go at %v, not at the press", press, n.relAt)
			}
			if n.start > 3.7 && n.end > 3.8 {
				t.Errorf("%s: a note still begins at %v", press, n.start)
			}
		}
		if l.loop.Sounding() {
			t.Errorf("%s: the loop still runs", press)
		}
		before := len(l.layers[0].pool.notes)
		loopSteps(l, ctx, 8)
		if n := len(l.layers[0].pool.notes); n > before {
			t.Errorf("%s: %d notes begun after it", press, n-before)
		}
	}
}

func TestLoopLinkLoadsStopped(t *testing.T) {
	l, ctx := loopFake(t)
	loopTwo(l, ctx)
	loopSteps(l, ctx, 3)
	v := l.linkValue()
	if b, err := base64.RawURLEncoding.DecodeString(v); err != nil || len(b) == 0 {
		t.Fatalf("the link holds %q: %v", v, err)
	}
	other, octx := loopFake(t)
	other.linkSet(v)
	if s := other.loop.State(); s != looper.Stopped {
		t.Fatalf("the link's loop is %v, not stopped", s)
	}
	loopSteps(other, octx, 5)
	if n := len(other.layers[0].pool.notes); n > 0 {
		t.Errorf("the link plays %d notes by itself", n)
	}
	if got := other.linkValue(); got != v {
		t.Errorf("the link comes back as %q, was %q", got, v)
	}
	// Its own link again leaves the loop playing: the page rewrites it.
	l.linkSet(v)
	if !l.loop.Sounding() {
		t.Error("its own link stopped the loop")
	}
}
