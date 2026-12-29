//go:build js && wasm && !canvasonly

package basin

import (
	"syscall/js"
	"testing"
	"time"
)

// A card's maps against those made here, in a browser: under Node there is no
// WebGL and it skips. make test-browser runs it.
func TestCardMakesTheMap(t *testing.T) {
	card := &Card{}
	if !card.Ready() {
		t.Skip("no WebGL 2: run under a browser (make test-browser)")
	}
	const side = 128
	for i := range Systems {
		if Systems[i].Density != 0 {
			continue // no card is asked for its sum
		}
		v := View{System: i}
		if Systems[i].Name == "leipnik" {
			v.Slice = 0.3 // at 0 the edge of the map is a line of its own
		}
		known := NewEnds(&Systems[i], 0, 0, v.Slice)
		known.Seed(v, time.Hour)
		here, there := newChart(v, known, side, cardFirst), newChart(v, known, side, cardFirst)
		began := time.Now()
		for !here.Finished() {
			here.Work(time.Hour)
		}
		cpu := time.Since(began)
		began = time.Now()
		for time.Since(began) < time.Minute && !there.Finished() {
			card.Settle(there)
			frameWait()
		}
		if !there.Finished() {
			t.Fatalf("%s: the card has not finished in a minute", Systems[i].Name)
		}
		gpu := time.Since(began)
		began = time.Now()
		whole := newChart(v, known, CardSide, 16)
		for time.Since(began) < time.Minute && !whole.Finished() {
			card.Settle(whole)
			frameWait()
		}
		t.Logf("%s: %d points across in %v, %d at a time", Systems[i].Name, CardSide, time.Since(began), card.Program("basin "+Systems[i].Name, nil).Points())
		apart, late := 0, 0
		for k := range here.Ends {
			switch {
			case here.Ends[k] != there.Ends[k]:
				apart++
			case abs(here.Ticks[k]-there.Ticks[k]) > 1+0.05*here.Ticks[k]:
				late++
			}
		}
		t.Logf("%s: %v here and %v on the card, %.2f%% end elsewhere and %.2f%% at another time", Systems[i].Name, cpu, gpu,
			100*float64(apart)/side/side, 100*float64(late)/side/side)
		if part := float64(apart) / side / side; part > cardApart[Systems[i].Name] {
			t.Errorf("%s: %.3f of the points end elsewhere on the card, %v at the most", Systems[i].Name, part, cardApart[Systems[i].Name])
		}
	}
}

// cardApart is how much of each map may end elsewhere in single precision: what
// lies in the finest of its borders, or was about a strange set for long.
var cardApart = map[string]float64{"magnets": 0.02, "newton": 0.001, "duffing": 0.3, "henon": 0.05, "leipnik": 0.1, "lorenz": 0.05, "halley": 0.001, "chebyshev": 0.02,
	"mandelbrot": 0.02, "cubic": 0.02, "ship": 0.02, "celtic": 0.02, "tricorn": 0.02, "spider": 0.02, "magnet": 0.02, "lambda": 0.02, "sine": 0.02, "rings": 0.02, "glynn": 0.02, "phoenix": 0.02,
	"buffalo": 0.02, "magnetsquare": 0.02, "nova": 0.02, "collatz": 0.02, "drop": 0.02, "ringlets": 0.02, "twin": 0.02, "root": 0.02,
	"AB": 0.02, "AAB": 0.02, "ABB": 0.02, "AABB": 0.02, "AAAB": 0.02, "AABAB": 0.02, "ABBBB": 0.02, "AAABBB": 0.02, "AABABB": 0.02, "AAAABBBB": 0.02, "ABAABBAB": 0.02, "BBBBBBAAAAAA": 0.02,
}

func abs(x float32) float32 { return max(x, -x) }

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
