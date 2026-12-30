//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/basin"
)

// The Knob Maps of a card against those made here, in a browser: under Node there is
// no WebGL and it skips. The rounding of a card's fewer digits is another, so single
// places of chaos and of the edges differ.
func TestCardMakesTheKnobMaps(t *testing.T) {
	if !basinCard.Staged() {
		t.Skip("no WebGL 2 with textures of floats: run under a browser (make test-browser)")
	}
	const side = 16
	for i, s := range knobMapSystems {
		c := knobMapCodes[i]()
		w := knobMapPlane{run: 1, axes: [2]int{0, 1}}
		for n, p := range c.constants {
			w.constants[n] = float64(p.Def)
		}
		plane := c.plane(w)
		var charts [2]*basin.Chart
		for k, from := range []int{side, basin.CardSide} {
			e := basin.NewExplorer()
			e.View = plane.View()
			e.Atlas = basin.Atlas{Side: from, First: from}
			began := time.Now()
			if k == 0 {
				e.Finish()
			} else {
				e.Settler = basinCard.Settle
			}
			for time.Since(began) < time.Minute {
				e.Advance(1.0 / 60)
				if e.Chart().Finished() {
					break
				}
				browserWait()
			}
			if charts[k] = e.Chart(); !charts[k].Finished() {
				t.Fatalf("%s: not finished in a minute, %d across", s.key, from)
			}
			t.Logf("%s: %d across in %v", s.key, from, time.Since(began).Round(time.Millisecond))
		}
		// The two grids share no place, so each of the coarse is held against the
		// commonest of those about it, where they agree.
		apart, held, off := 0, 0, 0.0
		step := basin.CardSide / side
		for row := range side {
			for col := range side {
				count, sum := map[uint8]int{}, 0.0
				for a := -2; a < 2; a++ {
					for b := -2; b < 2; b++ {
						at := (row*step+step/2+a)*basin.CardSide + col*step + step/2 + b
						count[charts[1].Ends[at]]++
						sum += float64(charts[1].Ticks[at]) / 16
					}
				}
				end := charts[0].Ends[row*side+col]
				for e, n := range count {
					if n == 16 {
						held++
						if e != end {
							apart++
						} else {
							off += math.Abs(sum - float64(charts[0].Ticks[row*side+col]))
						}
					}
				}
			}
		}
		t.Logf("%s: %d of %d places apart, and the exponent off by %.4f", s.key, apart, held, off/float64(max(held-apart, 1)))
		most := 0.03
		if s.key == "mira" {
			most = 0.08 // it loses next to nothing, so many of its rounds are next to chaos
		}
		if held < side*side/4 || float64(apart) > most*float64(held) {
			t.Errorf("%s: %d of %d places apart on the card", s.key, apart, held)
		}
	}
}

// browserWait lets the browser go on to its next frame.
func browserWait() {
	done := make(chan struct{})
	f := js.FuncOf(func(js.Value, []js.Value) any { close(done); return nil })
	js.Global().Call("setTimeout", f, 4)
	<-done
	f.Release()
}
