//go:build js && wasm

package drawnsound

import (
	"math"
	"syscall/js"
	"testing"
	"time"
)

// The script plays what the package plays, sample for sample.
func TestTheScriptIsThePlayer(t *testing.T) {
	made := js.Global().Get("Function").New("rate", Script+`
		const p = NewPlayer(rate);
		return {
			p, n: 0, took: 0,
			hear(h, levels, loud) { h = Object.assign(new Heard(), h); h.Levels = levels; h.Loud = loud; p.Hear(h); },
			set(s) { p.Set(Object.assign(new Settings(), s)); },
			next(n) { const x = new Float32Array(n), from = performance.now(); p.Next(x); this.took += performance.now() - from; return x; },
		};`).Invoke(testRate)
	p := NewPlayer(testRate)
	pictures := []*Score{
		painted(97, 180, func(x, y int) byte { return byte(x*y + 3*x) }), //nolint:gosec // any picture
		painted(40, 300, func(x, y int) byte { return byte(y ^ 7*x) }),   //nolint:gosec // as above
	}
	turn := func(s Settings) {
		p.Set(copied(s))
		made.Call("set", map[string]any{"Motion": s.Motion, "Seconds": s.Seconds, "Position": s.Position, "Low": s.Low, "High": s.High, "Hertz": s.Hertz, "Level": s.Level})
	}
	put := func(s *Score) {
		h := s.Heard(Ink{Floor: 0.2})
		p.Hear(h)
		levels, loud := js.Global().Get("Uint8Array").New(len(h.Levels)), js.Global().Get("Float32Array").New(len(h.Loud))
		js.CopyBytesToJS(levels, h.Levels)
		for i, v := range h.Loud {
			loud.SetIndex(i, v)
		}
		made.Call("hear", map[string]any{"Wide": h.Wide, "High": h.High}, levels, loud)
	}
	put(pictures[0])
	set := held
	took, seconds := time.Duration(0), 0.
	for i, change := range []func(){
		func() { set.Motion, set.Seconds = MotionScan, 0.3 },
		func() { put(pictures[1]) },
		func() { set.Hertz, set.Low, set.High = true, 9000, 100 },
		func() { set.Motion, set.Seconds = MotionSwing, 3 },
		func() { set.Motion, set.Position = MotionBack, 0.3 },
		func() { set.Motion, set.Hertz, set.Low = MotionHold, false, 20 },
		func() { p.Follow(0.2); made.Get("p").Call("Follow", 0.2) },
		func() { set.Motion = MotionOff },
	} {
		change()
		turn(set)
		out := make([]float32, 11025)
		from := time.Now()
		p.Next(out)
		took += time.Since(from)
		seconds += float64(len(out)) / testRate
		theirs := made.Call("next", len(out))
		for j, want := range out {
			if got := theirs.Index(j).Float(); math.Abs(got-float64(want)) > 1e-5 {
				t.Fatalf("after change %d sample %d is %v and not %v", i, j, got, want)
			}
		}
	}
	t.Logf("a second of sound takes the script %.2f ms and the package %.2f ms", made.Get("took").Float()/seconds, float64(took.Microseconds())/1000/seconds)
}
