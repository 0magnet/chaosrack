//go:build js && wasm && !canvasonly

package solidfractal

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/cardwork"
)

// A card's pictures against those made here, in a browser: under Node there is no
// WebGL and it skips. make test-browser runs it.
func TestCardMakesThePicture(t *testing.T) {
	card := &Card{Card: &cardwork.Card{}}
	if !card.Ready() {
		t.Skip("no WebGL 2: run under a browser (make test-browser)")
	}
	const side = 64
	for name, s := range map[string]Shape{
		"bulb 8": {Kind: Mandelbulb, Power: 8, Detail: 6, Cut: 1}, "bulb -5.5": {Kind: Mandelbulb, Power: -5.5, Detail: 6, Cut: 0.2},
		"box 2": {Kind: Mandelbox, Scale: 2, Inner: 0.5, Fold: 1, Detail: 8, Cut: 1}, "box -1.5": {Kind: Mandelbox, Scale: -1.5, Inner: 0.4, Fold: 1.2, Detail: 8, Cut: 0},
		"julia 1": {Kind: QuaternionJulia, C: JuliaConstants[0], Detail: 10, Cut: 1}, "julia 5": {Kind: QuaternionJulia, C: JuliaConstants[4], Slice: 0.1, Detail: 10, Cut: 1},
	} {
		of := Sighting{s, ViewOf(beampath.Point{1, 0, -0.4}, beampath.Point{0.4, 0.5, 1}, 3)}
		here, there := NewPicture(of, side, side), NewPicture(of, side, side)
		here.Work(time.Hour)
		for began := time.Now(); !there.Finished(); {
			if time.Since(began) > time.Minute {
				t.Fatalf("%s: the card has not finished in a minute", name)
			}
			if !card.Sight(there) && time.Since(began) > 30*time.Second {
				t.Fatalf("%s: the card does not take the program", name)
			}
			frameWait()
		}
		edge, off, seen := 0, 0, 0
		for i, a := range here.Texels {
			b := there.Texels[i]
			if (under(a) == 0) != (under(b) == 0) {
				edge++
				continue
			}
			if under(a) == 0 {
				continue
			}
			seen++
			if apart(int(a[0]), int(b[0])) > 12 || apart(int(a[1]), int(b[1])) > 12 || apart(under(a), under(b)) > deep/50 {
				off++
			}
		}
		t.Logf("%s: %d pixels show it, %d only on one of them, %d of another color, light or height", name, seen, edge, off)
		if seen < side*side/20 || edge > side*side/200 || off > seen/20 {
			t.Errorf("%s: the card's picture is another", name)
		}
	}
}

func apart(a, b int) int { return max(a-b, b-a) }

// frameWait lets the browser go on to its next frame.
func frameWait() {
	done := make(chan struct{})
	var f js.Func
	f = js.FuncOf(func(js.Value, []js.Value) any {
		close(done)
		f.Release()
		return nil
	})
	js.Global().Call("setTimeout", f, 16)
	<-done
}
