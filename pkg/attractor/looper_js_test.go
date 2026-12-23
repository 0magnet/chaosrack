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
	l := &loopRack{ctx: ctx, head: -1}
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
